import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.Paths;
import java.nio.charset.StandardCharsets;
import java.sql.Connection;
import java.sql.DriverManager;
import java.sql.PreparedStatement;
import java.util.List;
import java.util.Collections;
import java.util.HashMap;
import java.util.logging.Logger;
import net.bizkaia.bila.n4li.idioma.LocaleAplicacion;
import net.bizkaia.bila.n4li.utils.BilaProperties;
import net.bizkaia.bila.n4li.utils.CargaInicial;
import net.bizkaia.bila.n4li.utils.ConstantesLib;
import net.bizkaia.bila.n4li.utils.MensajesResourceBundle;
import net.bizkaia.bila.n4lm.entidades.FicheroParametrosEntrada;
import net.bizkaia.bila.n4lm.entidades.ObjModImp;
import net.bizkaia.bila.n4lm.entidades.ObjParametrosImpresion;
import net.bizkaia.yb25bezd.impresion.ModuloImpresionModelo;

public final class EnsayoPDFIVA {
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
                else if (c < 32) texto.append(String.format("\\u%04x", (int)c));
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
            Files.write(salida.resolve("RIM-" + tipo + ".txt"), registros, StandardCharsets.ISO_8859_1);
            Files.write(salida.resolve(String.format("RIM-%02d-%s.txt", ++numeroDocumento, tipo)), registros, StandardCharsets.ISO_8859_1);
            System.out.println("RIM " + tipo + "=" + registros.size());
            return registros;
        }
    }

    public static void main(String[] args) throws Exception {
        if (args.length != 1) {
            throw new IllegalArgumentException("Uso: EnsayoPDFIVA directorio-salida");
        }
        Path salida = Paths.get(args[0]);
        Files.createDirectories(salida);
        for (String nombre : new String[]{"YBIVA25.PDF", "YBIVA25B.PDF"}) {
            try (java.io.InputStream plantilla = EnsayoPDFIVA.class.getResourceAsStream("/net/bizkaia/yb25bezd/impresion/plantillas/" + nombre)) {
                if (plantilla == null) throw new IllegalStateException("Plantilla original ausente: " + nombre);
                Files.copy(plantilla, salida.resolve(nombre), java.nio.file.StandardCopyOption.REPLACE_EXISTING);
            }
        }
        Path soporte = salida.resolve("BFADAT.txt");
        boolean borrador = !Files.exists(salida.resolve("sin-borrador"));
        boolean telematico = Files.exists(salida.resolve("telematico"));
        boolean euskera = Files.exists(salida.resolve("euskera"));
        Path pdfSalida = salida.resolve(borrador ? "bila-iva.pdf" : "bila-iva-sin-borrador.pdf");
        if (!Files.isRegularFile(soporte)) {
            throw new IllegalArgumentException("Falta BFADAT.txt en " + salida);
        }
        boolean colectivo = Files.readAllBytes(soporte)[0] == '0';
        EnsayoFormatosIVA.prepararBases();
        Files.createDirectories(Paths.get(ConstantesLib.CARPETA_BASE, "Temp"));
        CargaInicial.setCarpetaTemp(salida.toFile());
        try (Connection conexion = DriverManager.getConnection("jdbc:sqlite:" + ConstantesLib.BD_INSTALACION_USUARIO);
             PreparedStatement sentencia = conexion.prepareStatement(
                 "UPDATE TBN4_INSTALACION SET VERSION_INSTALADA=? WHERE IDENTIFICADOR_PAQUETE='YB25BEZD'")) {
            sentencia.setString(1, System.getProperty("bila.versionIVA", "1.1.1"));
            sentencia.executeUpdate();
        }
        LocaleAplicacion.setIdioma("ES");
        BilaProperties propiedades = new BilaProperties();
        for (String clave : new String[] {"FicheroDatos", "FicheroErrores", "FicheroInternet", "Idioma",
                "FicheroPDF", "FicheroUnidad", "Modelo", "Ejercicio", "Periodo", "FormatoDatos", "BFA",
                "mostrarPantallaProgreso", "ModeloPadre", "EjercicioPadre", "PeriodoPadre",
                "imprimirHojasInternas", "imprimirBorrador", "parametroOpcional", "copiasInteresado", "Administracion"}) {
            propiedades.setKeyValue("Parametros", clave, "");
        }
        String modelo = System.getProperty("bila.modeloIVA", "303");
        propiedades.setKeyValue("Parametros", "Modelo", modelo);
        java.util.Properties entrada = new java.util.Properties();
        if (Files.exists(salida.resolve("entrada.properties"))) {
            try (java.io.Reader lector = Files.newBufferedReader(salida.resolve("entrada.properties"), StandardCharsets.UTF_8)) { entrada.load(lector); }
        }
        String periodo = entrada.getProperty("cabecera.idPeriodo", System.getProperty("bila.periodoIVA", modelo.equals("303") ? "1T" : "0A"));
        propiedades.setKeyValue("Parametros", "Periodo", periodo);
        FicheroParametrosEntrada parametros = new FicheroParametrosEntrada(propiedades);
        parametros.setModelo(modelo);
        parametros.setEjercicio(System.getProperty("bila.ejercicioIVA", modelo.equals("303") ? "2026" : "2025"));
        parametros.setPeriodo(periodo);
        parametros.setIdioma(euskera ? "E" : "C");
        parametros.setBfa("N");
        parametros.setFormatoDatos("S");
        parametros.setFicheroDatos(soporte.toString());
        parametros.setFicheroErrores(salida.resolve("BFAERR.txt").toString());
        parametros.setFicheroPDF(pdfSalida.toString());
        parametros.setFicheroInternet(telematico ? salida.resolve("bila-iva.zip").toString() : "");
        parametros.setFicheroUnidad(!telematico && !borrador ? salida.resolve("bila-iva.unidad").toString() : "");
        parametros.setImprimirBorrador(borrador);
        parametros.setImprimirHojasInternas(Files.exists(salida.resolve("hojas-internas")));
        parametros.setCopiasInteresado(Files.exists(salida.resolve("interesado")) ? "1" : "0");
        parametros.setAdministracion("S");
        propiedades.setKeyValue("Parametros", "Ejercicio", System.getProperty("bila.ejercicioIVA", modelo.equals("303") ? "2026" : "2025"));
        propiedades.setKeyValue("Parametros", "Idioma", euskera ? "E" : "C");
        propiedades.setKeyValue("Parametros", "BFA", "N");
        propiedades.setKeyValue("Parametros", "FicheroInternet", telematico ? salida.resolve("bila-iva.zip").toString() : "");
        propiedades.save(Paths.get(ConstantesLib.CARPETA_BASE, "Temp", "BFAPAR.txt").toString());
        ModuloImpresionModelo modulo = new ModuloTrazado(salida);
        modulo.incializaModulo();
        MensajesResourceBundle mensajes = new MensajesResourceBundle(
            "net.bizkaia.bila.n4pl.recursos.messages", "net.bizkaia.bila.n4pl.recursos.messages", "es");
        List<String> errores;
        Path excepcionEsperada = salida.resolve("excepcion-esperada.txt");
        boolean excepcionObservada = false;
        try {
            errores = (List<String>) modulo.procesar(parametros, mensajes, Logger.getLogger("EnsayoPDFIVA"));
        } catch (Exception error) {
            String firma = error.getClass().getName() + "\n" + error.getStackTrace()[0].getClassName() + "." + error.getStackTrace()[0].getMethodName();
            if (!Files.exists(excepcionEsperada) || !new String(Files.readAllBytes(excepcionEsperada), StandardCharsets.UTF_8).trim().equals(firma)) throw error;
            java.io.StringWriter traza = new java.io.StringWriter();
            error.printStackTrace(new java.io.PrintWriter(traza));
            Files.write(salida.resolve("excepcion-original.txt"), traza.toString().getBytes(StandardCharsets.UTF_8));
            errores = modulo.getListaErrores();
            excepcionObservada = true;
            System.out.println("Excepción original esperada: " + firma.replace('\n', ' '));
        }
        if (Files.exists(excepcionEsperada) && !excepcionObservada) throw new AssertionError("La excepción original esperada no ocurrió");
        Files.copy(Paths.get(ConstantesLib.BD_PLATAFORMA).getParent().resolve("bila.log"), salida.resolve("impresion.log"), java.nio.file.StandardCopyOption.REPLACE_EXISTING);
        System.out.println("errores=" + errores);
        Files.write(salida.resolve("incidencias.txt"), errores, StandardCharsets.UTF_8);
        if (Files.exists(salida.resolve("errores-esperados.txt"))) {
            List<String> esperados = Files.readAllLines(salida.resolve("errores-esperados.txt"), StandardCharsets.UTF_8);
            Collections.sort(esperados); Collections.sort(errores);
            if (esperados.isEmpty() || !esperados.equals(errores)) throw new AssertionError("Rechazo distinto: " + errores);
            System.out.println("PASS: rechazo original esperado");
            System.exit(0);
        }
        if (!errores.isEmpty()) throw new AssertionError("Errores originales: " + errores);
        if (!Files.isRegularFile(pdfSalida) || Files.size(pdfSalida) < 1000) throw new AssertionError("PDF original ausente o vacío");
        if (telematico) {
            Path texto = salida.resolve("BFANET.txt");
            Path archivo = salida.resolve("bila-iva.zip");
            if (!Files.isRegularFile(texto) || Files.size(texto) < 1000 || !Files.isRegularFile(archivo)) throw new AssertionError("Salida telemática ausente o vacía");
            try (java.util.zip.ZipFile zip = new java.util.zip.ZipFile(archivo.toFile())) {
                java.util.zip.ZipEntry entradaZip = zip.getEntry("bila-iva_zip.tmp");
                if (zip.size() != 1 || entradaZip == null) throw new AssertionError("ZIP original inesperado");
                try (java.io.InputStream contenido = zip.getInputStream(entradaZip); java.io.ByteArrayOutputStream bytes = new java.io.ByteArrayOutputStream()) {
                    byte[] bloque = new byte[8192];
                    int longitud;
                    while ((longitud = contenido.read(bloque)) != -1) bytes.write(bloque, 0, longitud);
                    if (!java.util.Arrays.equals(bytes.toByteArray(), Files.readAllBytes(texto))) throw new AssertionError("El ZIP no conserva el BFANET original");
                }
            }
        }
        System.out.println("pdf=" + Files.isRegularFile(pdfSalida));
        System.exit(0);
    }
}
