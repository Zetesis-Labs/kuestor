import java.io.InputStream;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.Paths;
import java.nio.file.StandardCopyOption;
import java.sql.Connection;
import java.sql.DriverManager;
import java.sql.PreparedStatement;
import java.util.ArrayList;
import java.util.Collections;
import java.util.List;
import java.util.Properties;
import java.util.TreeSet;
import net.bizkaia.bila.n4li.entidades.Actividad;
import net.bizkaia.bila.n4li.entidades.CabeceraDeclaracion;
import net.bizkaia.bila.n4li.entidades.DatosAviso;
import net.bizkaia.bila.n4li.entidades.DatosEspecificosDeclaracionYT;
import net.bizkaia.bila.n4li.entidades.DatosPresentacion;
import net.bizkaia.bila.n4li.entidades.DeclaracionCompleta;
import net.bizkaia.bila.n4li.entidades.Declarante;
import net.bizkaia.bila.n4li.entidades.Direccion;
import net.bizkaia.bila.n4li.entidades.Email;
import net.bizkaia.bila.n4li.entidades.ParametrosFicParam;
import net.bizkaia.bila.n4li.entidades.Telefono;
import net.bizkaia.bila.n4li.gestores.gestorErrores.entidades.ValidationError;
import net.bizkaia.bila.n4li.idioma.LocaleAplicacion;
import net.bizkaia.bila.n4li.utils.BigDecimalBila;
import net.bizkaia.bila.n4li.utils.CargaInicial;
import net.bizkaia.bila.n4li.utils.ConstantesLib;
import net.bizkaia.bila.n4li.utils.MensajesResourceBundle;
import net.bizkaia.bila.n4li.utils.MetodosComunes;
import net.bizkaia.yt19110d.entidades.DeclaracionModelo;
import net.bizkaia.yt19110d.negocio.interfaces.impl.DeclaracionModeloNegocioImp;

public final class Ensayo110 {
    static final String PAQUETE = "YT19110D";

    private static void copiarRecurso(String nombre, Path destino) throws Exception {
        try (InputStream entrada = Ensayo110.class.getResourceAsStream("/" + nombre)) {
            if (entrada == null) throw new IllegalStateException("Falta recurso oficial: " + nombre);
            Files.copy(entrada, destino, StandardCopyOption.REPLACE_EXISTING);
        }
    }

    public static void prepararBases() throws Exception {
        CargaInicial.cargarRutasCarpetas();
        Path plataforma = Paths.get(ConstantesLib.BD_PLATAFORMA);
        Path carpeta = plataforma.getParent();
        Files.createDirectories(carpeta);
        copiarRecurso("plataforma.sqlite", plataforma);
        Files.copy(Paths.get("/originales/InstalacionModelos.sqlite"), carpeta.resolve("InstalacionModelos.sqlite"), StandardCopyOption.REPLACE_EXISTING);
        copiarRecurso("modelo" + PAQUETE + ".sqlite", carpeta.resolve("modelo" + PAQUETE + ".sqlite"));
        CargaInicial.setCarpetaBasesDatos(carpeta.toFile());
        CargaInicial.setFicheroConfiguracion(Paths.get(System.getProperty("user.home"), "BFA", "BFAConfig.txt").toFile());
        CargaInicial.iniciarLog(carpeta.resolve("bila.log").toString());
        CargaInicial.crearTablasPlataformaUsuario();
        CargaInicial.crearTablasInstalacionUsuario();
        try (Connection conexion = DriverManager.getConnection("jdbc:sqlite:" + ConstantesLib.BD_INSTALACION_USUARIO);
             PreparedStatement sentencia = conexion.prepareStatement(
                 "INSERT INTO TBN4_INSTALACION (IDENTIFICADOR_PAQUETE, VERSION_INSTALADA) VALUES (?, ?)")) {
            sentencia.setString(1, PAQUETE);
            sentencia.setString(2, System.getProperty("bila.version110", "1.1.3"));
            sentencia.executeUpdate();
            sentencia.setString(1, "N4BILA");
            sentencia.setString(2, "1.1.62");
            sentencia.executeUpdate();
        }
        CargaInicial.cargarBaseDatosEstaticas();
        Files.createDirectories(Paths.get(ConstantesLib.CARPETA_BASE, "Temp"));
    }

    static Properties leerEntrada(Path salida) throws Exception {
        Properties entrada = new Properties();
        if (Files.exists(salida.resolve("entrada.properties"))) {
            try (java.io.Reader lector = Files.newBufferedReader(salida.resolve("entrada.properties"), StandardCharsets.UTF_8)) { entrada.load(lector); }
        }
        return entrada;
    }

    static void aplicar(Object objeto, Properties entrada, String prefijo) throws Exception {
        for (String clave : entrada.stringPropertyNames()) {
            if (!clave.startsWith(prefijo + ".")) continue;
            String propiedad = clave.substring(prefijo.length() + 1);
            String setter = "set" + Character.toUpperCase(propiedad.charAt(0)) + propiedad.substring(1);
            java.lang.reflect.Method metodo = null;
            for (java.lang.reflect.Method candidato : objeto.getClass().getMethods()) {
                if (candidato.getName().equals(setter) && candidato.getParameterTypes().length == 1) metodo = candidato;
            }
            if (metodo == null) throw new IllegalArgumentException("Propiedad desconocida: " + clave);
            Class<?> tipo = metodo.getParameterTypes()[0];
            String texto = entrada.getProperty(clave);
            Object valor;
            if (tipo == BigDecimalBila.class) valor = new BigDecimalBila(new java.math.BigDecimal(texto).setScale(Math.max(2, new java.math.BigDecimal(texto).scale())).toPlainString());
            else if (tipo == String.class) valor = texto;
            else if (tipo == boolean.class) { if (!texto.equals("true") && !texto.equals("false")) throw new IllegalArgumentException(clave); valor = Boolean.valueOf(texto); }
            else if (tipo == int.class) valor = Integer.valueOf(texto);
            else if (tipo == long.class) valor = Long.valueOf(texto);
            else throw new IllegalArgumentException("Tipo no admitido: " + clave);
            metodo.invoke(objeto, valor);
        }
    }

    private static void inventariar(Path salida, Object[] objetos, String[] nombres) throws Exception {
        TreeSet<String> filas = new TreeSet<String>();
        for (int i = 0; i < objetos.length; i++) {
            for (java.lang.reflect.Method metodo : objetos[i].getClass().getMethods()) {
                if (!metodo.getName().startsWith("set") || metodo.getParameterTypes().length != 1) continue;
                String propiedad = metodo.getName().substring(3);
                filas.add(nombres[i] + "." + Character.toLowerCase(propiedad.charAt(0)) + propiedad.substring(1) + "\t" + metodo.getParameterTypes()[0].getName());
            }
        }
        Files.write(salida.resolve("tipos-publicos.tsv"), filas, StandardCharsets.UTF_8);
    }

    private static List<String> observar(Object objeto, String prefijo) throws Exception {
        TreeSet<String> filas = new TreeSet<String>();
        for (java.lang.reflect.Method metodo : objeto.getClass().getMethods()) {
            if (metodo.getParameterTypes().length != 0 || !metodo.getName().startsWith("get")) continue;
            if (metodo.getReturnType() != BigDecimalBila.class && metodo.getReturnType() != int.class) continue;
            if (!metodo.getName().startsWith("getImp")) continue;
            String nombre = metodo.getName().substring(3);
            filas.add(prefijo + "." + Character.toLowerCase(nombre.charAt(0)) + nombre.substring(1) + "\t" + String.valueOf(metodo.invoke(objeto)));
        }
        return new ArrayList<String>(filas);
    }

    private static List<String> normalizarCeros(List<String> filas) {
        List<String> resultado = new ArrayList<String>();
        for (String fila : filas) resultado.add(fila.endsWith("\t0") ? fila + ".00" : fila);
        return resultado;
    }

    private static void compararEsperado(Path salida, String esperado, List<String> observado, String titulo) throws Exception {
        if (!Files.exists(salida.resolve(esperado))) return;
        List<String> esperados = Files.readAllLines(salida.resolve(esperado), StandardCharsets.UTF_8);
        List<String> copia = new ArrayList<String>(observado);
        Collections.sort(esperados);
        Collections.sort(copia);
        if (!esperados.equals(copia)) throw new AssertionError(titulo + " distinto: " + copia);
        System.out.println("PASS: " + titulo + " esperado");
    }

    public static void main(String[] args) throws Exception {
        if (args.length != 1) throw new IllegalArgumentException("Uso: Ensayo110 directorio-salida");
        Path salida = Paths.get(args[0]);
        Files.createDirectories(salida);
        Properties entrada = leerEntrada(salida);
        for (String clave : entrada.stringPropertyNames()) {
            if (!clave.matches("(cabecera|declarante|yt|declaracion|presentacion)\\.[A-Za-z][A-Za-z0-9]*")) throw new IllegalArgumentException("Entrada desconocida: " + clave);
        }
        boolean euskera = Files.exists(salida.resolve("euskera"));
        boolean telematico = Files.exists(salida.resolve("telematico"));
        boolean borrador = !Files.exists(salida.resolve("sin-borrador"));
        prepararBases();
        LocaleAplicacion.setIdioma(euskera ? "EU" : "ES");
        if (Files.exists(salida.resolve("hojas-internas"))) {
            Files.write(Paths.get(ConstantesLib.CARPETA_BASE, "Temp", ConstantesLib.BFAPAR), "[Parametros]\nimprimirHojasInternas=S\n".getBytes(StandardCharsets.ISO_8859_1));
        }
        int ejercicio = Integer.parseInt(System.getProperty("bila.ejercicio110", "2026"));

        CabeceraDeclaracion cabecera = new CabeceraDeclaracion();
        cabecera.setId(1); cabecera.setIdModelo("110"); cabecera.setIdEjercicio(ejercicio); cabecera.setIdPeriodo("1T");
        cabecera.setPaquete(PAQUETE); cabecera.setFamilia("110/111"); cabecera.setNifDeclarante("12345678Z");
        aplicar(cabecera, entrada, "cabecera");
        Declarante obligado = new Declarante();
        obligado.setTelefonos(javafx.collections.FXCollections.<Telefono>observableArrayList());
        obligado.setEmails(javafx.collections.FXCollections.<Email>observableArrayList());
        obligado.setDirecciones(javafx.collections.FXCollections.<Direccion>observableArrayList());
        obligado.setActividades(javafx.collections.FXCollections.<Actividad>observableArrayList());
        obligado.setNif("12345678Z"); obligado.setNombre("ANA"); obligado.setApellido1("PRUEBA"); obligado.setApellido2("GOMEZ");
        aplicar(obligado, entrada, "declarante");
        DatosEspecificosDeclaracionYT yt = new DatosEspecificosDeclaracionYT();
        yt.setNifDeclarante(obligado.getNif()); yt.setMarcaUsoFamilia110111(true); yt.setGranEmpresa(false); yt.setNoGranEmpresa(true);
        aplicar(yt, entrada, "yt");
        obligado.setDatosEspecificosDeclaracionYT(yt);
        DeclaracionModelo declaracion = new DeclaracionModelo(obligado, cabecera);
        declaracion.setId(cabecera.getId());
        aplicar(declaracion, entrada, "declaracion");
        DatosPresentacion presentacion = new DatosPresentacion();
        presentacion.setIdioma(euskera ? ConstantesLib.IDIOMA_E : ConstantesLib.IDIOMA_C);
        presentacion.setLocalidad("BILBAO"); presentacion.setDia("15"); presentacion.setMes(euskera ? "Apirila" : "Abril"); presentacion.setAnyo(Integer.toString(ejercicio));
        aplicar(presentacion, entrada, "presentacion");
        inventariar(salida, new Object[]{cabecera, obligado, yt, declaracion, presentacion}, new String[]{"cabecera", "declarante", "yt", "declaracion", "presentacion"});

        DeclaracionModeloNegocioImp negocio = new DeclaracionModeloNegocioImp();
        MensajesResourceBundle mensajes = new MensajesResourceBundle(
            ConstantesLib.PAQUETE_RECURSOS_MENSAJES_LIBRERIA, "net.bizkaia.yt19110d.recursos.messages", LocaleAplicacion.getLocale().getLanguage());

        DatosAviso aviso = negocio.validarAccionDeclaracion(obligado, cabecera, null, ConstantesLib.ACCION_PRESENTAR_DECLARACION);
        List<String> avisos = new ArrayList<String>();
        if (aviso != null) avisos.add((aviso.isEsBloqueante() ? "BLOQUEANTE" : "AVISO") + "\t" + aviso.getMensajeAviso());
        Files.write(salida.resolve("aviso-accion.txt"), avisos, StandardCharsets.UTF_8);
        compararEsperado(salida, "aviso-accion-esperado.txt", avisos, "aviso de acción");

        negocio.crearTablasModeloUsuario();
        List<String> persistencia = new ArrayList<String>();
        boolean declaranteGrabado = net.bizkaia.bila.n4li.negocio.NegocioFactoryLI.getDeclaranteNegocio().grabarDeclarante(obligado, "ALTA");
        persistencia.add("grabarDeclarante\t" + declaranteGrabado);
        boolean grabada = negocio.grabarDeclaracion(obligado, cabecera);
        persistencia.add("grabarDeclaracion\t" + grabada + "\tid=" + cabecera.getId() + "\tidModelo=" + cabecera.getIdModelo() + "\tfamilia=" + cabecera.getFamilia());
        declaracion.setId(cabecera.getId());
        declaracion.setEjercicio(cabecera.getIdEjercicio());
        declaracion.setModelo(cabecera.getIdModelo());
        declaracion.setPeriodo(cabecera.getIdPeriodo());

        List<String> antes = observar(declaracion, "antes");
        if (!Files.exists(salida.resolve("sin-calculos"))) negocio.calculosPantalla(declaracion);
        List<String> calculos = new ArrayList<String>(antes);
        calculos.addAll(observar(declaracion, "despues"));
        List<ValidationError> erroresPantalla = negocio.validarDeclaracion(declaracion, "", false);
        List<String> textos = new ArrayList<String>();
        for (ValidationError error : erroresPantalla) textos.add(error.getTypeError() + "\t" + error.getaPropiedades() + "\t" + error.getErrorText());
        Files.write(salida.resolve("errores-pantalla.txt"), textos, StandardCharsets.UTF_8);
        System.out.println("errores de pantalla=" + textos);
        compararEsperado(salida, "errores-pantalla-esperados.txt", textos, "rechazo de pantalla");

        if (grabada) {
            boolean modificada = negocio.modificarDeclaracion(cabecera, declaracion, mensajes);
            persistencia.add("modificarDeclaracion\t" + modificada + "\tresultado=" + cabecera.getResultado() + "\ttipoResultado=" + cabecera.getTipoResultado());
            if (modificada) {
                Object leida = negocio.obtenerDatosDeclaracion(obligado, cabecera);
                List<String> memoria = normalizarCeros(observar(declaracion, "declaracion"));
                List<String> base = normalizarCeros(observar(leida, "declaracion"));
                persistencia.add("relectura\t" + (memoria.equals(base) ? "igual salvo escala de ceros (0 en memoria, 0.00 leido)" : "distinta"));
                if (!memoria.equals(base)) { persistencia.add("memoria\t" + memoria); persistencia.add("base\t" + base); }
            }
        }
        calculos.add("cabecera.resultado\t" + cabecera.getResultado());
        calculos.add("cabecera.tipoResultado\t" + cabecera.getTipoResultado());
        Files.write(salida.resolve("calculos.tsv"), calculos, StandardCharsets.UTF_8);
        Files.write(salida.resolve("persistencia.txt"), persistencia, StandardCharsets.UTF_8);

        String modelo = cabecera.getIdModelo();
        presentacion.setRutaFicherosMI(salida.toString());
        presentacion.setRutaCompletaFicPDF(salida.resolve("bila-110.pdf").toString());
        presentacion.setRutaCompletaFicInternet(telematico ? salida.resolve("bila-110." + modelo).toString() : "");
        presentacion.setEsFicheroTelematico(telematico);
        DeclaracionCompleta completa = new DeclaracionCompleta();
        completa.setDeclaracion(declaracion); completa.setCabeceraDeclaracion(cabecera); completa.setDatosPresentacion(presentacion);
        ArrayList<DeclaracionCompleta> declaraciones = new ArrayList<DeclaracionCompleta>();
        declaraciones.add(completa);
        if (!negocio.generarFicheroDatos(declaraciones, salida.toString())) {
            Files.copy(Paths.get(ConstantesLib.BD_PLATAFORMA).getParent().resolve("bila.log"), salida.resolve("bila.log"), StandardCopyOption.REPLACE_EXISTING);
            throw new AssertionError("BFADAT no generado");
        }
        System.out.println("BFADAT=" + Files.size(salida.resolve(ConstantesLib.BFADAT)));

        String rutaPDF = presentacion.getRutaCompletaFicPDF();
        if (borrador) rutaPDF = rutaPDF.substring(0, rutaPDF.lastIndexOf('.')) + "_" + ConstantesLib.ZIRRIBORROA + rutaPDF.substring(rutaPDF.lastIndexOf('.'));
        ParametrosFicParam parametros = new ParametrosFicParam();
        parametros.setRutaFicheroInternet(presentacion.getRutaCompletaFicInternet());
        parametros.setRutaFicheroPDF(rutaPDF);
        parametros.setRutaFicherosMI(salida.toString());
        parametros.setImprimirBorrador(borrador);
        String rutaParametros = MetodosComunes.generarFicheroParametros(cabecera, parametros);
        Files.copy(Paths.get(ConstantesLib.BD_PLATAFORMA).getParent().resolve("bila.log"), salida.resolve("programa.log"), StandardCopyOption.REPLACE_EXISTING);
        if (rutaParametros == null || rutaParametros.isEmpty() || !Files.isRegularFile(salida.resolve(ConstantesLib.BFAPAR))) throw new AssertionError("BFAPAR no generado");
        System.out.println("BFAPAR=" + Files.size(salida.resolve(ConstantesLib.BFAPAR)));
        System.exit(0);
    }
}
