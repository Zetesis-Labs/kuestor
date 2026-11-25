import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.Paths;
import java.util.ArrayList;
import java.util.List;
import java.util.Random;
import net.bizkaia.bila.n4li.utils.ValidacionPaisIntracomunitario;
import net.bizkaia.bila.n4li.utils.ValidacionesGenericas;
import net.bizkaia.bila.n4li.utils.MetodosComunes;
import net.bizkaia.bila.n4li.entidades.Periodo;
import net.bizkaia.bila.n4li.idioma.LocaleAplicacion;
import net.bizkaia.bila.n4li.utils.BigDecimalBila;
import net.bizkaia.bila.n4li.utils.MensajesResourceBundle;
import net.bizkaia.bila.n4li.gestores.gestorErrores.entidades.ValidationError;
import net.bizkaia.bila.n4li.gestores.gestorErrores.entidades.ListaErrores;
import net.bizkaia.yb20349d.entidades.Operacion;
import net.bizkaia.yb20349d.entidades.Rectificacion;
import net.bizkaia.yb20349d.negocio.interfaces.impl.OperacionNegocioImp;
import net.bizkaia.yb20349d.negocio.interfaces.impl.RectificacionNegocioImp;
import net.bizkaia.yb20349d.utils.ValidacionPaisIntracomunitario349;

public class EnsayoReglas349 {
    public static void main(String[] args) throws Exception {
        if (args.length != 1) throw new IllegalArgumentException("Falta directorio de salida");
        Path salida = Paths.get(args[0]);
        Files.createDirectories(salida);
        String[][] casos = {
            {"AT", "U12345678"}, {"BE", "0123456789"}, {"BG", "123456789"},
            {"CY", "12345678A"}, {"CZ", "12345678"}, {"DE", "123456789"},
            {"DK", "12345678"}, {"EE", "101234567"}, {"EL", "123456789"},
            {"FI", "12345678"}, {"FR", "11123456782"}, {"GB", "GD000"},
            {"HR", "12345678901"}, {"HU", "12345678"}, {"IE", "1234567A"},
            {"IT", "12345678901"}, {"LT", "123456719"}, {"LU", "12345678"},
            {"LV", "12345678901"}, {"MT", "12345678"}, {"NL", "123456782B01"},
            {"PL", "1234567890"}, {"PT", "123456789"}, {"RO", "1234567890"},
            {"SE", "123456789012"}, {"SI", "12345678"}, {"SK", "1234567890"},
            {"XI", "GD000"}
        };
        List<String> filas = new ArrayList<>();
        for (String[] c : casos) {
            String pais = c[0], nif = c[1];
            boolean valido;
            if ("FR".equals(pais)) valido = ValidacionPaisIntracomunitario349.validarFrancia(nif);
            else if ("NL".equals(pais)) valido = ValidacionPaisIntracomunitario349.validarHolanda(nif);
            else if ("LV".equals(pais)) valido = ValidacionPaisIntracomunitario349.validarLetonia(nif);
            else valido = ValidacionPaisIntracomunitario.validar(nif, pais);
            filas.add(pais + "," + nif + "," + valido);
        }
        Random azar = new Random(349);
        for (String[] c : casos) {
            String pais = c[0];
            if ("FR".equals(pais) || "NL".equals(pais) || "GB".equals(pais) || "XI".equals(pais)) continue;
            boolean encontrado = false;
            for (int intento=0; intento<200000; intento++) {
                String nif = candidato(pais, azar);
                boolean valido = "LV".equals(pais) ? ValidacionPaisIntracomunitario349.validarLetonia(nif) : ValidacionPaisIntracomunitario.validar(nif, pais);
                if (valido) {
                    filas.add(pais + "," + nif + ",true");
                    encontrado = true;
                    break;
                }
            }
            if (!encontrado) throw new IllegalStateException("Sin positivo para " + pais);
        }
        Files.write(salida.resolve("nif-349.csv"), filas, StandardCharsets.UTF_8);
        List<String> declarantes = new ArrayList<>();
        for (String nif : new String[]{"12345678Z", "12345678A", "X1234567L", "B12345674", "P1234567G"}) {
            declarantes.add(nif + "," + ValidacionesGenericas.validarNIFoCIFoExtranjero(nif));
        }
        Files.write(salida.resolve("nif-declarante.csv"), declarantes, StandardCharsets.UTF_8);
        List<String> nombres = new ArrayList<>();
        for (String[] fila : new String[][]{
            {"12345678Z","SEGUNDO DECLARANTE"},
            {"12345678Z","APELLIDO UNO NOMBRE"},
            {"B12345674","EMPRESA"},
            {"X1234567L","PERSONA"},
            {"X1234567L","PERSONA EXTRANJERA"}
        }) nombres.add(fila[0]+","+fila[1]+","+ValidacionesGenericas.validaNombreSegunNIF(fila[0],fila[1]));
        Files.write(salida.resolve("nombre-declarante-349.csv"), nombres, StandardCharsets.UTF_8);
        String[][] periodos = {
            {"2B", "1", "2", "1M", "1", "1"},
            {"2B", "1", "2", "3M", "3", "3"},
            {"2T", "4", "6", "1T", "1", "3"},
            {"2T", "4", "6", "2T", "4", "6"},
            {"2T", "4", "6", "3T", "7", "9"}
        };
        List<String> comparaciones = new ArrayList<>();
        for (String[] fila : periodos) {
            Periodo declaracion = new Periodo();
            declaracion.setMesInicio(Integer.parseInt(fila[1]));
            declaracion.setMesFin(Integer.parseInt(fila[2]));
            Periodo rectificado = new Periodo();
            rectificado.setMesInicio(Integer.parseInt(fila[4]));
            rectificado.setMesFin(Integer.parseInt(fila[5]));
            comparaciones.add(fila[0]+","+fila[3]+","+MetodosComunes.comprobarPeriodoAnteriorDentroPosterior(declaracion,rectificado));
        }
        Files.write(salida.resolve("periodos-349.csv"), comparaciones, StandardCharsets.UTF_8);
        Ensayo349.prepararBases();
        new ListaErrores();
        LocaleAplicacion.setIdioma("ES");
        MensajesResourceBundle mensajes = new MensajesResourceBundle(
            "net.bizkaia.bila.n4li.recursos.messages", "net.bizkaia.yb20349d.recursos.messages", "ES");
        List<String> negocio = new ArrayList<>();
        String[] claves = {"A","E","H","I","M","S","T","R","D","C"};
        for (String clave : claves) {
            Operacion caso = operacionBase(clave);
            if ("C".equals(clave)) sustituto(caso, "15345678901");
            negocio.add(resultadoOperacion(clave, caso, mensajes));
        }
        negocio.add(resultadoOperacion("C_sin_sustituto", operacionBase("C"), mensajes));
        Operacion mismo = operacionBase("C"); sustituto(mismo,"11123456782");
        negocio.add(resultadoOperacion("C_mismo_nif", mismo, mensajes));
        Operacion noC = operacionBase("A"); sustituto(noC,"15345678901");
        negocio.add(resultadoOperacion("A_con_sustituto", noC, mensajes));
        Operacion britanico = operacionBase("A"); britanico.setCodPaisOperador("GB"); britanico.setNifOperador("GD000");
        negocio.add(resultadoOperacion("GB_2026", britanico, mensajes));
        Operacion irlandaNorte = operacionBase("I"); irlandaNorte.setCodPaisOperador("XI"); irlandaNorte.setNifOperador("GD000");
        negocio.add(resultadoOperacion("XI_servicio", irlandaNorte, mensajes));
        Operacion cero = operacionBase("A"); cero.setImpBaseImponible(new BigDecimalBila("0.00"));
        negocio.add(resultadoOperacion("base_cero", cero, mensajes));
        Operacion negativo = operacionBase("A"); negativo.setImpBaseImponible(new BigDecimalBila("-1.00"));
        negocio.add(resultadoOperacion("base_negativa", negativo, mensajes));
        negocio.add(resultadoOperacion("I_2009", operacionBase("I"), mensajes, 2009, "4T"));
        negocio.add(resultadoOperacion("I_2010", operacionBase("I"), mensajes, 2010, "1T"));
        negocio.add(resultadoOperacion("H_2011_1T", operacionBase("H"), mensajes, 2011, "1T"));
        negocio.add(resultadoOperacion("H_2011_3T", operacionBase("H"), mensajes, 2011, "3T"));
        negocio.add(resultadoOperacion("R_2019", operacionBase("R"), mensajes, 2019, "4T"));
        negocio.add(resultadoOperacion("R_2020", operacionBase("R"), mensajes, 2020, "1T"));
        Files.write(salida.resolve("negocio-operacion-349.csv"), negocio, StandardCharsets.UTF_8);
        List<String> rectificaciones = new ArrayList<>();
        rectificaciones.add(resultadoRectificacion("importe", rectificacionBase(), mensajes));
        Rectificacion sinCambios = rectificacionBase();
        sinCambios.setImpBaseImponibleRect(new BigDecimalBila("150.00"));
        rectificaciones.add(resultadoRectificacion("sin_cambios", sinCambios, mensajes));
        Rectificacion otros = rectificacionBase();
        otros.setTipoRectificacionImporte(false); otros.setTipoRectificacionOtrosDatos(true);
        rectificaciones.add(resultadoRectificacion("otros_solo_importe", otros, mensajes));
        Rectificacion otrosNombre = rectificacionBase();
        otrosNombre.setTipoRectificacionImporte(false); otrosNombre.setTipoRectificacionOtrosDatos(true);
        otrosNombre.setNombreOperadorRect("NOMBRE NUEVO");
        rectificaciones.add(resultadoRectificacion("otros_nombre", otrosNombre, mensajes));
        Rectificacion otrosCero = rectificacionBase();
        otrosCero.setTipoRectificacionImporte(false); otrosCero.setTipoRectificacionOtrosDatos(true);
        otrosCero.setImpBaseImponibleRect(new BigDecimalBila("0.00"));
        rectificaciones.add(resultadoRectificacion("otros_base_cero", otrosCero, mensajes));
        Rectificacion cuatro = rectificacionBase(); cuatro.setEjercicio(2022); cuatro.setPeriodo("1T");
        rectificaciones.add(resultadoRectificacion("cuatro_anos_fuera", cuatro, mensajes));
        Rectificacion cuatroDentro = rectificacionBase(); cuatroDentro.setEjercicio(2022); cuatroDentro.setPeriodo("4T");
        rectificaciones.add(resultadoRectificacion("cuatro_anos_dentro", cuatroDentro, mensajes));
        Rectificacion mismoPeriodo = rectificacionBase(); mismoPeriodo.setEjercicio(2026); mismoPeriodo.setPeriodo("2T");
        rectificaciones.add(resultadoRectificacion("mismo_periodo", mismoPeriodo, mensajes));
        Rectificacion sinFlags = rectificacionBase(); sinFlags.setTipoRectificacionImporte(false);
        rectificaciones.add(resultadoRectificacion("sin_flags", sinFlags, mensajes));
        Rectificacion ambosFlags = rectificacionBase(); ambosFlags.setTipoRectificacionOtrosDatos(true);
        rectificaciones.add(resultadoRectificacion("ambos_flags", ambosFlags, mensajes));
        Files.write(salida.resolve("negocio-rectificacion-349.csv"), rectificaciones, StandardCharsets.UTF_8);
        List<String> clavesRectificacion = new ArrayList<>();
        for (String[] fila : new String[][]{
            {"I","2009","4T"},{"I","2010","1T"},{"S","2009","4T"},
            {"H","2011","1T"},{"H","2011","3T"},{"M","2010","4T"},
            {"R","2019","4T"},{"R","2020","1T"},
            {"D","2019","4T"},{"C","2019","4T"}
        }) {
            List<ValidationError> errores = new RectificacionNegocioImp().validarTiposOperacionEjercicioPeriodo(
                Integer.parseInt(fila[1]), fila[2], fila[0], new ArrayList<ValidationError>(), mensajes, false, "tipoOperacion");
            clavesRectificacion.add(fila[0]+","+fila[1]+","+fila[2]+","+errores.size());
        }
        Files.write(salida.resolve("claves-historicas-rectificacion-349.csv"), clavesRectificacion, StandardCharsets.UTF_8);
        System.out.println("NIF 349: " + filas.size() + " vectores");
    }

    private static String candidato(String pais, Random azar) {
        String digitos = "";
        int longitud = 9;
        if ("AT".equals(pais) || "DK".equals(pais) || "FI".equals(pais) || "HU".equals(pais) || "LU".equals(pais) || "MT".equals(pais) || "SI".equals(pais) || "CZ".equals(pais)) longitud=8;
        if ("BE".equals(pais) || "PL".equals(pais) || "RO".equals(pais) || "SK".equals(pais) || "BG".equals(pais)) longitud=10;
        if ("HR".equals(pais) || "IT".equals(pais) || "LV".equals(pais)) longitud=11;
        if ("SE".equals(pais)) longitud=12;
        for (int i=0;i<longitud;i++) digitos += azar.nextInt(10);
        if ("AT".equals(pais)) return "U"+digitos.substring(0,8);
        if ("CY".equals(pais)) return digitos.substring(0,8)+(char)('A'+azar.nextInt(26));
        if ("IE".equals(pais)) return digitos.substring(0,7)+(char)('A'+azar.nextInt(26));
        if ("EE".equals(pais)) return "10"+digitos.substring(0,7);
        if ("IT".equals(pais)) return digitos.substring(0,7)+"001"+digitos.substring(10);
        if ("LT".equals(pais)) return digitos.substring(0,7)+"1"+digitos.substring(8);
        if ("SE".equals(pais)) return digitos.substring(0,10)+"01";
        if ("BE".equals(pais)) return "0"+digitos.substring(1);
        if ("SK".equals(pais)) return "1"+digitos.substring(1,2)+"2"+digitos.substring(3);
        if ("RO".equals(pais) || "DK".equals(pais) || "PT".equals(pais) || "SI".equals(pais) || "MT".equals(pais)) return "1"+digitos.substring(1);
        if ("CZ".equals(pais)) return "1"+digitos.substring(1);
        return digitos;
    }

    private static Operacion operacionBase(String clave) {
        Operacion o = new Operacion();
        o.setNifDeclarante("00000000T");
        o.setCodPaisOperador("FR");
        o.setNifOperador("11123456782");
        o.setNombreOperador("OPERADOR PRUEBA");
        o.setTipoOperacion(clave);
        o.setImpBaseImponible(new BigDecimalBila("150.00"));
        o.setNifSustituto(""); o.setNombreSustituto(""); o.setCodPaisSustituto("");
        return o;
    }

    private static void sustituto(Operacion o, String nif) {
        o.setCodPaisSustituto("FR"); o.setNifSustituto(nif); o.setNombreSustituto("SUSTITUTO PRUEBA");
    }

    private static String resultadoOperacion(String nombre, Operacion o, MensajesResourceBundle mensajes) {
        return resultadoOperacion(nombre,o,mensajes,2026,"1T");
    }

    private static String resultadoOperacion(String nombre, Operacion o, MensajesResourceBundle mensajes, int ejercicio, String periodo) {
        try {
            List<ValidationError> errores = new OperacionNegocioImp().validarObjeto(
                o, mensajes, false, false, ejercicio, periodo, new ArrayList<ValidationError>());
            StringBuilder fila = new StringBuilder(nombre);
            for (ValidationError e : errores) fila.append(",").append(e.getTypeError());
            return fila.toString();
        } catch (Exception e) {
            throw new IllegalStateException(nombre,e);
        }
    }

    private static Rectificacion rectificacionBase() {
        Rectificacion r = new Rectificacion();
        r.setNifDeclarante("00000000T"); r.setEjercicio(2025); r.setPeriodo("4T");
        r.setCodPaisOperador("FR"); r.setNifOperador("11123456782");
        r.setNombreOperador("OPERADOR PRUEBA"); r.setTipoOperacion("A");
        r.setImpBaseImponible(new BigDecimalBila("150.00"));
        r.setCodPaisSustituto(""); r.setNifSustituto(""); r.setNombreSustituto("");
        r.setCodPaisOperadorRect("FR"); r.setNifOperadorRect("11123456782");
        r.setNombreOperadorRect("OPERADOR PRUEBA"); r.setTipoOperacionRect("A");
        r.setImpBaseImponibleRect(new BigDecimalBila("200.00"));
        r.setCodPaisSustitutoRect(""); r.setNifSustitutoRect(""); r.setNombreSustitutoRect("");
        r.setTipoRectificacionImporte(true); r.setTipoRectificacionOtrosDatos(false);
        return r;
    }

    private static String resultadoRectificacion(String nombre, Rectificacion r, MensajesResourceBundle mensajes) {
        try {
            List<ValidationError> errores = new RectificacionNegocioImp().validarObjeto(
                r, mensajes, false, false, 2026, "2T", new ArrayList<ValidationError>());
            StringBuilder fila = new StringBuilder(nombre);
            for (ValidationError e : errores) fila.append(",").append(e.getTypeError());
            return fila.toString();
        } catch (Exception e) {
            throw new IllegalStateException(nombre,e);
        }
    }
}
