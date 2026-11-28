import java.io.File;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.Paths;
import java.nio.file.StandardCopyOption;
import java.util.ArrayList;
import java.util.Collections;
import java.util.HashMap;
import java.util.List;
import java.util.logging.Level;
import java.util.logging.Logger;
import net.bizkaia.bila.n4li.idioma.LocaleAplicacion;
import net.bizkaia.bila.n4li.utils.BilaProperties;
import net.bizkaia.bila.n4li.utils.CargaInicial;
import net.bizkaia.bila.n4li.utils.ConstantesLib;
import net.bizkaia.bila.n4li.utils.FileUtils;
import net.bizkaia.bila.n4li.utils.MensajesResourceBundle;
import net.bizkaia.bila.n4li.utils.MetodosComunes;
import net.bizkaia.bila.n4lm.entidades.FicheroParametrosEntrada;
import net.bizkaia.bila.n4lm.entidades.ObjModImp;
import net.bizkaia.bila.n4lm.entidades.ObjParametrosImpresion;
import net.bizkaia.yt19110d.impresion.ModuloImpresionModelo;

public final class EnsayoPDF110 {
    private static final class ModuloTrazado extends ModuloImpresionModelo {
        private final Path salida;
        private int numeroDocumento;

        ModuloTrazado(Path salida) {
            this.salida = salida;
        }

        private static String json(String valor) {
            if (valor == null) return "null";
            StringBuilder texto = new StringBuilder("\"");
            for (char c : valor.toCharArray()) {
                if (c == '"' || c == '\\') texto.append('\\').append(c);
                else if (c < 32) texto.append(String.format("\\u%04x", (int) c));
                else texto.append(c);
            }
            return texto.append('"').toString();
        }

        private static void observar(ObjModImp objeto, String ruta, java.util.Map<String, String> salida) {
            if (objeto == null) return;
            Object valor = objeto.getValorPropiedad();
            if (valor != null) salida.put(ruta, valor.toString());
            for (java.util.Map.Entry<String, ObjModImp> entrada : objeto.getPropiedades().entrySet()) observar(entrada.getValue(), ruta.isEmpty() ? entrada.getKey() : ruta + "." + entrada.getKey(), salida);
        }

        @Override
        public List<String> imprimeDocumento(ObjModImp valores, List<HashMap<String, ObjModImp>> listas,
                boolean rim, ObjParametrosImpresion parametros, String tipo, boolean alternativo,
                boolean administracion) throws Exception {
            java.util.Map<String, String> captura = new java.util.TreeMap<String, String>();
            observar(valores, "", captura);
            for (int i = 0; listas != null && i < listas.size(); i++) {
                for (java.util.Map.Entry<String, ObjModImp> entrada : listas.get(i).entrySet()) observar(entrada.getValue(), "listas." + i + "." + entrada.getKey(), captura);
            }
            StringBuilder documento = new StringBuilder("{\n");
            boolean primero = true;
            for (java.util.Map.Entry<String, String> entrada : captura.entrySet()) {
                if (!primero) documento.append(",\n");
                primero = false;
                documento.append(json(entrada.getKey())).append(": ").append(json(entrada.getValue()));
            }
            documento.append("\n}\n");
            Files.write(salida.resolve(String.format("valores-%02d-%s.json", numeroDocumento + 1, tipo)), documento.toString().getBytes(StandardCharsets.UTF_8));
            List<String> registros = super.imprimeDocumento(valores, listas, rim, parametros, tipo, alternativo, administracion);
            Files.write(salida.resolve(String.format("RIM-%02d-%s.txt", ++numeroDocumento, tipo)), registros, StandardCharsets.ISO_8859_1);
            System.out.println("RIM " + tipo + "=" + registros.size());
            return registros;
        }
    }

    private static void recalcularHash(Path salida, Path texto) throws Exception {
        List<String> lineas = Files.readAllLines(texto, StandardCharsets.ISO_8859_1);
        String declarado = "";
        List<String> cuerpo = new ArrayList<String>();
        boolean dentroRC = false;
        for (String linea : lineas) {
            String recortada = linea.trim();
            if (recortada.startsWith("<HASH>")) declarado = recortada.substring(6, recortada.indexOf("</HASH>"));
            if (recortada.startsWith("<RC")) { dentroRC = true; continue; }
            if (recortada.startsWith("</RC")) { dentroRC = false; continue; }
            if (dentroRC || recortada.equals("<ENVIO>") || recortada.equals("</ENVIO>")) continue;
            cuerpo.add(linea);
        }
        List<String> resultado = new ArrayList<String>();
        resultado.add("declarado\t" + declarado);
        String clave = FileUtils.rightPad("BIZKAIKO FORU ALDUNDIA", 64);
        for (String nombre : new String[]{"UTF-8", "ISO-8859-1"}) {
            java.nio.charset.Charset codificacion = java.nio.charset.Charset.forName(nombre);
            File intermedio = salida.resolve("hash-intermedio-" + nombre + ".tmp").toFile();
            MetodosComunes.escribeFicheroGrandeADisco(intermedio.getAbsolutePath(), cuerpo, codificacion);
            File tratado = FileUtils.convertirUTF2ANSI(intermedio, codificacion);
            resultado.add("updateHash\t" + nombre + "\t" + FileUtils.updateHash(tratado, clave, codificacion));
            resultado.add("updateHashV2\t" + nombre + "\t" + FileUtils.updateHashV2(tratado, clave, codificacion));
            intermedio.delete();
            if (!tratado.equals(intermedio)) tratado.delete();
        }
        Files.write(salida.resolve("hash-xml.tsv"), resultado, StandardCharsets.UTF_8);
        System.out.println("hash=" + resultado);
    }

    public static void main(String[] args) throws Exception {
        if (args.length != 1) throw new IllegalArgumentException("Uso: EnsayoPDF110 directorio-salida");
        Path salida = Paths.get(args[0]);
        Files.createDirectories(salida);
        Path parametrosFichero = salida.resolve(ConstantesLib.BFAPAR);
        if (!Files.isRegularFile(salida.resolve(ConstantesLib.BFADAT)) || !Files.isRegularFile(parametrosFichero)) throw new IllegalArgumentException("Faltan BFADAT.txt o BFAPAR.txt en " + salida);
        boolean euskera = Files.exists(salida.resolve("euskera"));
        Ensayo110.prepararBases();
        CargaInicial.setCarpetaTemp(salida.toFile());
        LocaleAplicacion.setIdioma(euskera ? "EU" : "ES");
        try (java.io.InputStream plantilla = EnsayoPDF110.class.getResourceAsStream("/net/bizkaia/yt19110d/impresion/plantillas/YTM11019.PDF")) {
            if (plantilla == null) throw new IllegalStateException("Plantilla original ausente");
            Files.copy(plantilla, salida.resolve("YTM11019.PDF"), StandardCopyOption.REPLACE_EXISTING);
        }
        Files.copy(parametrosFichero, salida.resolve("BFAPAR-programa.txt"), StandardCopyOption.REPLACE_EXISTING);
        BilaProperties propiedades = MetodosComunes.leeFicheroProperties(parametrosFichero.toString());
        if (Files.exists(salida.resolve("interesado"))) propiedades.setKeyValue("Parametros", "copiasInteresado", "1");
        if (Files.exists(salida.resolve("administracion"))) propiedades.setKeyValue("Parametros", "Administracion", "S");
        propiedades.save(parametrosFichero.toString());
        FicheroParametrosEntrada parametros = new FicheroParametrosEntrada(propiedades);
        boolean telematico = !MetodosComunes.esVacio(parametros.getFicheroInternet());
        boolean borrador = parametros.isImprimirBorrador();
        Path pdfSalida = Paths.get(parametros.getFicheroPDF());
        Path erroresFichero = Paths.get(parametros.getFicheroErrores());
        Files.deleteIfExists(erroresFichero);
        Logger registro = MetodosComunes.obtenerLogMI(erroresFichero.toString(), "logModuloImpresion", false, Level.INFO);
        MensajesResourceBundle mensajes = new MensajesResourceBundle(
            "net.bizkaia.bila.n4lm.recursos.messages", "net.bizkaia.yt19110d.recursos.messages", euskera ? "eu" : "es");
        ModuloImpresionModelo modulo = new ModuloTrazado(salida);
        modulo.incializaModulo();
        List<String> errores;
        Path excepcionEsperada = salida.resolve("excepcion-esperada.txt");
        boolean excepcionObservada = false;
        try {
            errores = (List<String>) modulo.procesar(parametros, mensajes, registro);
        } catch (Exception error) {
            String firma = error.getClass().getName() + "\n" + error.getStackTrace()[0].getClassName() + "." + error.getStackTrace()[0].getMethodName();
            java.io.StringWriter traza = new java.io.StringWriter();
            error.printStackTrace(new java.io.PrintWriter(traza));
            Files.write(salida.resolve("excepcion-original.txt"), traza.toString().getBytes(StandardCharsets.UTF_8));
            if (!Files.exists(excepcionEsperada) || !new String(Files.readAllBytes(excepcionEsperada), StandardCharsets.UTF_8).trim().equals(firma)) throw error;
            errores = modulo.getListaErrores();
            excepcionObservada = true;
            System.out.println("Excepción original esperada: " + firma.replace('\n', ' '));
        } finally {
            MetodosComunes.cerrarLog(registro);
        }
        if (Files.exists(excepcionEsperada) && !excepcionObservada) throw new AssertionError("La excepción original esperada no ocurrió");
        Files.copy(Paths.get(ConstantesLib.BD_PLATAFORMA).getParent().resolve("bila.log"), salida.resolve("impresion.log"), StandardCopyOption.REPLACE_EXISTING);
        System.out.println("errores=" + errores);
        Files.write(salida.resolve("incidencias.txt"), errores, StandardCharsets.UTF_8);
        if (Files.exists(salida.resolve("errores-esperados.txt"))) {
            List<String> esperados = Files.readAllLines(salida.resolve("errores-esperados.txt"), StandardCharsets.UTF_8);
            Collections.sort(esperados); Collections.sort(errores);
            if (esperados.isEmpty() || !esperados.equals(errores)) throw new AssertionError("Rechazo distinto: " + errores);
            System.out.println("PASS: rechazo original esperado");
            System.exit(0);
        }
        if (!errores.isEmpty() && !borrador) throw new AssertionError("Errores originales: " + errores);
        if (!Files.isRegularFile(pdfSalida) || Files.size(pdfSalida) < 1000) throw new AssertionError("PDF original ausente o vacío: " + pdfSalida);
        if (telematico) {
            Path texto = salida.resolve("BFANET.txt");
            Path archivo = Paths.get(parametros.getFicheroInternet());
            if (!Files.isRegularFile(texto) || Files.size(texto) < 500 || !Files.isRegularFile(archivo)) throw new AssertionError("Salida telemática ausente o vacía");
            List<String> entradas = new ArrayList<String>();
            try (java.util.zip.ZipFile zip = new java.util.zip.ZipFile(archivo.toFile())) {
                for (java.util.Enumeration<? extends java.util.zip.ZipEntry> e = zip.entries(); e.hasMoreElements();) {
                    java.util.zip.ZipEntry entradaZip = e.nextElement();
                    entradas.add(entradaZip.getName() + "\t" + entradaZip.getSize());
                    try (java.io.InputStream contenido = zip.getInputStream(entradaZip); java.io.ByteArrayOutputStream bytes = new java.io.ByteArrayOutputStream()) {
                        byte[] bloque = new byte[8192];
                        int longitud;
                        while ((longitud = contenido.read(bloque)) != -1) bytes.write(bloque, 0, longitud);
                        Files.write(salida.resolve("zip-" + entradaZip.getName().replace('/', '_')), bytes.toByteArray());
                        entradas.add(entradaZip.getName() + "\tigual-a-BFANET\t" + java.util.Arrays.equals(bytes.toByteArray(), Files.readAllBytes(texto)));
                    }
                }
            }
            Files.write(salida.resolve("zip-entradas.tsv"), entradas, StandardCharsets.UTF_8);
            System.out.println("zip=" + entradas);
            recalcularHash(salida, texto);
        }
        System.out.println("pdf=" + Files.isRegularFile(pdfSalida));
        System.exit(0);
    }
}
