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
import java.util.List;
import net.bizkaia.bila.n4li.entidades.PersonaContacto;
import net.bizkaia.bila.n4li.entidades.CabeceraDeclaracion;
import net.bizkaia.bila.n4li.entidades.FormatoOficialImport;
import net.bizkaia.bila.n4li.entidades.ObjResultadoGestorGeneral;
import net.bizkaia.bila.n4li.gestores.gestorFicheros.entidades.ErrorModImp;
import net.bizkaia.bila.n4li.gestores.gestorFicheros.entidades.ObjRegistroGeneral;
import net.bizkaia.bila.n4li.gestores.gestorImportacion.negocio.interfaces.impl.GestorFicherosImportacionNegocioImp;
import net.bizkaia.bila.n4li.idioma.LocaleAplicacion;
import net.bizkaia.bila.n4li.utils.CargaInicial;
import net.bizkaia.bila.n4li.utils.ConstantesLib;
import net.bizkaia.yb20349d.entidades.DeclaracionCompleta349;
import net.bizkaia.yb20349d.entidades.Operacion;
import net.bizkaia.yb20349d.utils.ValidacionPaisIntracomunitario349;
import net.bizkaia.yb20349d.negocio.interfaces.impl.ImportacionFormatoOficialNegocioImp;

public final class Ensayo349 {
    private static void copiarRecurso(String nombre, Path destino) throws Exception {
        try (InputStream entrada = Ensayo349.class.getResourceAsStream("/" + nombre)) {
            if (entrada == null) {
                throw new IllegalStateException("Falta recurso oficial: " + nombre);
            }
            Files.copy(entrada, destino, StandardCopyOption.REPLACE_EXISTING);
        }
    }

    public static void prepararBases() throws Exception {
        CargaInicial.cargarRutasCarpetas();
        Path plataforma = Paths.get(ConstantesLib.BD_PLATAFORMA);
        Path carpeta = plataforma.getParent();
        Files.createDirectories(carpeta);
        copiarRecurso("plataforma.sqlite", plataforma);
        Files.copy(Paths.get("/originales/InstalacionModelos.sqlite"), carpeta.resolve("InstalacionModelos.sqlite"));
        copiarRecurso("modeloYB20349D.sqlite", carpeta.resolve("modeloYB20349D.sqlite"));
        CargaInicial.setCarpetaBasesDatos(carpeta.toFile());
        CargaInicial.setFicheroConfiguracion(Paths.get(System.getProperty("user.home"), "BFA", "BFAConfig.txt").toFile());
        CargaInicial.iniciarLog(carpeta.resolve("bila.log").toString());
        CargaInicial.crearTablasPlataformaUsuario();
        CargaInicial.crearTablasInstalacionUsuario();
        try (Connection conexion = DriverManager.getConnection("jdbc:sqlite:" + ConstantesLib.BD_INSTALACION_USUARIO);
             PreparedStatement sentencia = conexion.prepareStatement(
                 "INSERT INTO TBN4_INSTALACION (IDENTIFICADOR_PAQUETE, VERSION_INSTALADA) VALUES (?, ?)")) {
            sentencia.setString(1, "YB20349D");
            sentencia.setString(2, System.getProperty("bila.version349", "1.1.5"));
            sentencia.executeUpdate();
            sentencia.setString(1, "N4BILA");
            sentencia.setString(2, "1.1.62");
            sentencia.executeUpdate();
        }
        CargaInicial.cargarBaseDatosEstaticas();
    }

    private static void comprobar(boolean condicion, String mensaje) {
        if (!condicion) {
            throw new AssertionError(mensaje);
        }
    }

    private static CabeceraDeclaracion cabecera() {
        CabeceraDeclaracion cabecera = new CabeceraDeclaracion();
        cabecera.setIdModelo("349");
        cabecera.setIdEjercicio(2026);
        cabecera.setIdPeriodo("02");
        cabecera.setPaquete("YB20349D");
        return cabecera;
    }

    private static ArrayList<ObjRegistroGeneral> analizar(
        GestorFicherosImportacionNegocioImp parser, List<String> lineas, String caso) throws Exception {
        ArrayList<ObjRegistroGeneral> registros = new ArrayList<ObjRegistroGeneral>();
        for (int i = 0; i < lineas.size(); i++) {
            String linea = lineas.get(i);
            int longitud = linea.startsWith("8") ? 400 : 500;
            comprobar(linea.length() == longitud, caso + ": línea " + (i + 1) + ": longitud " + linea.length());
            String tipo = parser.identificaTipoRegistro(linea);
            ObjRegistroGeneral registro = parser.parseaRegistro(linea, tipo, i + 1, true);
            comprobar(registro != null, "BILA no analizó la línea " + (i + 1));
            registro = parser.adaptaKeysObjetoPA(registro, tipo);
            comprobar(registro != null, "BILA no adaptó la línea " + (i + 1));
            registro.setTipoReg(tipo);
            registros.add(registro);
            System.out.println(caso + "_registro=" + (i + 1) + " tipo=" + tipo
                + " errores=" + registro.getListaErroresDeclaracion().size());
            for (ErrorModImp error : registro.getListaErroresDeclaracion()) {
                System.out.println(caso + "_error_parseo=" + error.getCodigo() + " " + error.getDescripcion());
            }
            comprobar(registro.getListaErroresDeclaracion().isEmpty(), caso + ": error de parseo en línea " + (i + 1));
        }
        return registros;
    }

    public static void main(String[] args) throws Exception {
        comprobar(args.length == 1, "Uso: Ensayo349 /ruta/349.txt");
        Path fichero = Paths.get(args[0]);
        comprobar(Files.isRegularFile(fichero), "No existe el TXT: " + fichero);
        String[] sufijosFranceses = {"11123456782", "15345678901", "12345678901", "AB12CD34EF5", "12000000000"};
        boolean[] admitidos = {true, true, false, false, false};
        for (int i = 0; i < sufijosFranceses.length; i++) {
            boolean real = ValidacionPaisIntracomunitario349.validarFrancia(sufijosFranceses[i]);
            comprobar(real == admitidos[i], "Validación francesa inesperada: " + sufijosFranceses[i]);
            System.out.println("validacion_FR=" + sufijosFranceses[i] + "|" + real);
        }
        prepararBases();
        LocaleAplicacion.setIdioma("ES");

        GestorFicherosImportacionNegocioImp parser = new GestorFicherosImportacionNegocioImp();
        parser.inicializar("349", "2026", "02", "ES", "YB20349D");
        comprobar(parser.getGestorFicheros() != null, "BILA no inicializó el parser oficial");
        List<String> lineas = Files.readAllLines(fichero, StandardCharsets.ISO_8859_1);
        comprobar(lineas.size() == 3 || lineas.size() == 4, "Se esperaban 3 o 4 registros en el TXT de Go");
        ArrayList<ObjRegistroGeneral> registros = analizar(parser, lineas, "valido");
        comprobar(CargaInicial.getListaInfoModelos().containsKey("3492026YB20349D"),
            "El catálogo BILA no cargó el modelo 349/2026");
        ObjResultadoGestorGeneral resultado = new ImportacionFormatoOficialNegocioImp()
            .validaImportacionFormatoOficial(registros, cabecera(), new ObjResultadoGestorGeneral(), 0.0);
        comprobar(resultado != null, "BILA no devolvió resultado de validación");
        comprobar(resultado.isResultado(), "BILA no completó la validación del TXT");
        System.out.println("resultado=" + resultado.isResultado() + " mensaje=" + resultado.getMensaje());
        if (resultado.getListaErroresValidacion() != null) {
            for (String error : resultado.getListaErroresValidacion()) {
                System.out.println("error_validacion=" + error);
            }
        }
        comprobar(resultado.getListaErroresValidacion() == null || resultado.getListaErroresValidacion().isEmpty(),
            "BILA encontró errores de validación en el TXT de Go");
        if (resultado.getListaAvisos() != null) {
            for (String aviso : resultado.getListaAvisos()) {
                System.out.println("aviso=" + aviso);
            }
        }
        if (resultado.getListaInfoRecibida() != null) {
            for (FormatoOficialImport info : resultado.getListaInfoRecibida()) {
                System.out.println("info=" + info.getNumero() + " " + info.getMensaje());
            }
        }
        ArrayList<Object> declaraciones = resultado.getListaDeclaraciones();
        comprobar(declaraciones != null, "BILA no devolvió lista de declaraciones");
        comprobar(declaraciones.size() == 1, "Se esperaba una declaración validada");
        System.out.println("declaraciones=" + declaraciones.size());
        for (Object objeto : declaraciones) {
            comprobar(objeto instanceof DeclaracionCompleta349, "Tipo de declaración inesperado: " + objeto.getClass());
            DeclaracionCompleta349 declaracion = (DeclaracionCompleta349) objeto;
            comprobar("00000000T".equals(declaracion.getDeclaracionModelo().getDeclarante().getNif()),
                "NIF del declarante inesperado");
            comprobar("PRUEBA GOMEZ ANA".equals(declaracion.getDeclaracionModelo().getDeclarante().getNombreCompleto()),
                "Nombre normalizado inesperado");
            comprobar("2M".equals(declaracion.getDeclaracionModelo().getPeriodo()), "Período BILA inesperado");
            comprobar(declaracion.getDeclaracionModelo().getEjercicio() == 2026, "Ejercicio inesperado");
            System.out.println("declarante=" + declaracion.getDeclaracionModelo().getDeclarante().getNif()
                + "|" + declaracion.getDeclaracionModelo().getDeclarante().getNombreCompleto()
                + " periodo=" + declaracion.getDeclaracionModelo().getPeriodo()
                + " ejercicio=" + declaracion.getDeclaracionModelo().getEjercicio());
            comprobar(declaracion.getDeclaracionModelo().getDeclarante().getPersonasContacto().size() == 1,
                "Se esperaba una persona de contacto");
            PersonaContacto contacto = declaracion.getDeclaracionModelo().getDeclarante().getPersonasContacto().get(0);
            comprobar("ANA PRUEBA".equals(contacto.getNombreCompleto()), "Contacto inesperado");
            comprobar("944123456".equals(contacto.getTelefono()), "Teléfono de contacto inesperado");
            System.out.println("contacto=" + contacto.getNombreCompleto() + "|" + contacto.getTelefono());
            ArrayList<Operacion> operaciones = declaracion.getListaOperaciones();
            System.out.println("operaciones=" + (operaciones == null ? 0 : operaciones.size()));
            comprobar(operaciones != null && operaciones.size() == 2, "Se esperaban 2 operaciones A/I");
            boolean vistoA = false;
            boolean vistoI = false;
            java.math.BigDecimal total = java.math.BigDecimal.ZERO;
            if (operaciones != null) {
                for (Operacion operacion : operaciones) {
                    System.out.println("operacion=" + operacion.getTipoOperacion() + "|" + operacion.getIdFiscalComExt()
                        + "|" + operacion.getNombreOperador() + "|" + operacion.getImpBaseImponible());
                    comprobar("FR 11123456782".equals(operacion.getIdFiscalComExt()), "NIF-IVA de operador inesperado");
                    comprobar("PROVEEDOR FRANCES".equals(operacion.getNombreOperador()), "Nombre de operador inesperado");
                    total = total.add(operacion.getImpBaseImponible());
                    if ("A".equals(operacion.getTipoOperacion())) {
                        comprobar(operacion.getImpBaseImponible().compareTo(new java.math.BigDecimal("150.00")) == 0,
                            "Base A inesperada");
                        comprobar(!vistoA, "Operación A duplicada");
                        vistoA = true;
                    } else if ("I".equals(operacion.getTipoOperacion())) {
                        comprobar(operacion.getImpBaseImponible().compareTo(new java.math.BigDecimal("20.02")) == 0,
                            "Base I inesperada");
                        comprobar(!vistoI, "Operación I duplicada");
                        vistoI = true;
                    }
                }
            }
            comprobar(vistoA && vistoI, "Se esperaba una operación A y otra I");
            comprobar(total.compareTo(new java.math.BigDecimal("170.02")) == 0, "Total inesperado");
        }

        List<String> invalidas = new ArrayList<String>();
        for (String linea : lineas) {
            invalidas.add(linea.replace("11123456782", "12345678901"));
        }
        comprobar(!invalidas.equals(lineas), "No se localizó el NIF-IVA para el caso negativo");
        ObjResultadoGestorGeneral negativo = new ImportacionFormatoOficialNegocioImp()
            .validaImportacionFormatoOficial(analizar(parser, invalidas, "invalido"),
                cabecera(), new ObjResultadoGestorGeneral(), 0.0);
        comprobar(negativo.getListaErroresValidacion() != null
            && negativo.getListaErroresValidacion().size() == 2,
            "BILA debía detectar dos errores de operador intracomunitario");
        for (String error : negativo.getListaErroresValidacion()) {
            System.out.println("error_nif_operador=" + error);
            comprobar(error.contains("NIF del operador intracomunitario erróneo"),
                "BILA devolvió otro error en el caso negativo");
        }
    }
}
