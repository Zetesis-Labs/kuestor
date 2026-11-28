import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.Paths;
import java.nio.charset.StandardCharsets;
import java.sql.Connection;
import java.sql.DriverManager;
import java.sql.PreparedStatement;
import java.util.List;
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
import net.bizkaia.yb20349d.impresion.ModuloImpresionModelo;

public final class EnsayoPDF349 {
    private static final class ModuloTrazado extends ModuloImpresionModelo {
        private final Path salida;
        private int numeroDocumento;

        ModuloTrazado(Path salida) {
            this.salida = salida;
        }

        @Override
        public List<String> imprimeDocumento(ObjModImp valores, List<HashMap<String, ObjModImp>> listas,
                boolean rim, ObjParametrosImpresion parametros, String tipo, boolean alternativo,
                boolean administracion) throws Exception {
            List<String> registros = super.imprimeDocumento(valores, listas, rim, parametros, tipo, alternativo, administracion);
            Files.write(salida.resolve("RIM-" + tipo + ".txt"), registros, StandardCharsets.ISO_8859_1);
            Files.write(salida.resolve(String.format("RIM-%02d-%s.txt", ++numeroDocumento, tipo)), registros, StandardCharsets.ISO_8859_1);
            System.out.println("RIM " + tipo + "=" + registros.size());
            if (Files.exists(salida.resolve("espera-entre-documentos"))) Thread.sleep(1100);
            return registros;
        }
    }

    public static void main(String[] args) throws Exception {
        if (args.length != 1) {
            throw new IllegalArgumentException("Uso: EnsayoPDF349 directorio-salida");
        }
        Path salida = Paths.get(args[0]);
        Files.createDirectories(salida);
        Path soporte = salida.resolve("BFADAT.txt");
        boolean borrador = !Files.exists(salida.resolve("sin-borrador"));
        boolean telematico = Files.exists(salida.resolve("telematico"));
        boolean euskera = Files.exists(salida.resolve("euskera"));
        Path pdfSalida = salida.resolve(borrador ? "bila-349.pdf" : "bila-349-sin-borrador.pdf");
        if (!Files.isRegularFile(soporte)) {
            throw new IllegalArgumentException("Falta BFADAT.txt en " + salida);
        }
        boolean colectivo = Files.readAllBytes(soporte)[0] == '0';
        Ensayo349.prepararBases();
        Files.createDirectories(Paths.get(ConstantesLib.CARPETA_BASE, "Temp"));
        CargaInicial.setCarpetaTemp(salida.toFile());
        try (Connection conexion = DriverManager.getConnection("jdbc:sqlite:" + ConstantesLib.BD_INSTALACION_USUARIO);
             PreparedStatement sentencia = conexion.prepareStatement(
                 "UPDATE TBN4_INSTALACION SET VERSION_INSTALADA=? WHERE IDENTIFICADOR_PAQUETE='YB20349D'")) {
            sentencia.setString(1, System.getProperty("bila.version349", "1.1.5"));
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
        propiedades.setKeyValue("Parametros", "Modelo", "349");
        String periodo = System.getProperty("bila.periodo349", "2M");
        propiedades.setKeyValue("Parametros", "Periodo", periodo);
        FicheroParametrosEntrada parametros = new FicheroParametrosEntrada(propiedades);
        parametros.setModelo("349");
        parametros.setEjercicio("2026");
        parametros.setPeriodo(periodo);
        parametros.setIdioma(euskera ? "E" : "C");
        parametros.setBfa("N");
        parametros.setFormatoDatos("S");
        parametros.setFicheroDatos(soporte.toString());
        parametros.setFicheroErrores(salida.resolve("BFAERR.txt").toString());
        parametros.setFicheroPDF(pdfSalida.toString());
        parametros.setFicheroInternet(telematico ? salida.resolve("bila-349.349").toString() : "");
        parametros.setFicheroUnidad(!telematico && !borrador ? salida.resolve("bila-349.unidad").toString() : "");
        parametros.setImprimirBorrador(borrador);
        parametros.setImprimirHojasInternas(false);
        parametros.setCopiasInteresado("0");
        parametros.setAdministracion("S");
        ModuloImpresionModelo modulo = new ModuloTrazado(salida);
        modulo.incializaModulo();
        MensajesResourceBundle mensajes = new MensajesResourceBundle(
            "net.bizkaia.bila.n4pl.recursos.messages", "net.bizkaia.bila.n4pl.recursos.messages", "es");
        List<String> errores = modulo.procesar(parametros, mensajes, Logger.getLogger("EnsayoPDF349"));
        System.out.println("errores=" + errores);
        if (!telematico && !borrador) {
            if (!errores.contains("908.GRV") || Files.exists(pdfSalida)) {
                throw new AssertionError("Papel final 349/2026 debía rechazarse con 908.GRV");
            }
            return;
        }
        if (!errores.isEmpty() || !Files.isRegularFile(pdfSalida) || Files.size(pdfSalida) < 1000) {
            throw new AssertionError("El módulo no generó PDF válido: " + errores);
        }
        String paginas = new String(Files.readAllBytes(salida.resolve("BFAINFO.txt")), StandardCharsets.ISO_8859_1);
        if (telematico) {
            if (!paginas.contains(colectivo ? "NET_INS_COL" : "NET_INS_IND") || !Files.isRegularFile(salida.resolve("BFANET.txt"))
                    || Files.size(salida.resolve("BFANET.txt")) < 1000
                    || !Files.isRegularFile(salida.resolve("RIM-NET_IMPRESO.txt"))) {
                throw new AssertionError("Faltan los artefactos de la ruta telemática");
            }
        } else if (!paginas.contains("PAPEL_IMPRESO_DECLAR") || !paginas.contains("HOJA_PDF")
                || !paginas.contains("SOPORTE")) {
            throw new AssertionError("No se generaron las tres hojas del borrador");
        }
        System.out.println("pdf=true");
    }
}
