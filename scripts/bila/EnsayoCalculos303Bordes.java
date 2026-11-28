import java.lang.reflect.Method;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Paths;
import java.util.ArrayList;
import java.util.List;
import net.bizkaia.bila.n4li.entidades.CabeceraDeclaracion;
import net.bizkaia.bila.n4li.entidades.Declarante;
import net.bizkaia.bila.n4li.entidades.DatosEspecificosDeclaracionIVA;
import net.bizkaia.bila.n4li.utils.BigDecimalBila;
import net.bizkaia.yb25bezd.entidades.DeclaracionModelo;
import net.bizkaia.yb25bezd.entidades.DeclaracionModelo303;
import net.bizkaia.yb25bezd.validaciones.ValidacionesDeclaracion;
import net.bizkaia.yb25bezd.validaciones.ValidacionesDeclaracion303;
import net.bizkaia.yb25bezd.calculos.modelo303.ivadevengado.CalcularRgCuota1303;
import net.bizkaia.yb25bezd.calculos.modelo303.ivadevengado.CalcularRgCuota2303;
import net.bizkaia.yb25bezd.calculos.modelo303.ivadevengado.CalcularRgCuota3303;
import net.bizkaia.yb25bezd.calculos.modelo303.ivadevengado.CalcularRgCuota5303;
import net.bizkaia.yb25bezd.calculos.modelo303.ivadevengado.CalcularReCuota1303;
import net.bizkaia.yb25bezd.calculos.modelo303.ivadevengado.CalcularReCuota2303;
import net.bizkaia.yb25bezd.calculos.modelo303.ivadevengado.CalcularReCuota3303;
import net.bizkaia.yb25bezd.calculos.modelo303.ivadevengado.CalcularReCuota4303;
import net.bizkaia.yb25bezd.calculos.modelo303.ivadevengado.CalcularTotalCuotaDev303;
import net.bizkaia.yb25bezd.calculos.modelo303.ivadeducible.CalcularTotalDeducir303;
import net.bizkaia.yb25bezd.calculos.modelo303.otrosdatos.CalcularDifDevengadoDeducible303;
import net.bizkaia.yb25bezd.calculos.modelo303.otrosdatos.CalcularPorcentajeBizkaia303;
import net.bizkaia.yb25bezd.calculos.modelo303.otrosdatos.CalcularCuotaBizk303;
import net.bizkaia.yb25bezd.calculos.modelo303.resultado.CalcularTotalCuotaResultado303;
import net.bizkaia.yb25bezd.calculos.modelo303.resultado.CalcularSinActividad303;
import net.bizkaia.yb25bezd.calculos.modelo303.resultado.CalcularCompensarDevolverIngresar303;
import net.bizkaia.yb25bezd.calculos.modelo303.resultado.CalcularIngresadoAnt303;
import net.bizkaia.yb25bezd.calculos.modelo303.resultado.CalcularDevueltoAnt303;
import net.bizkaia.yb25bezd.calculos.modelo303.resultado.CalcularTotalDeuda303;
import net.bizkaia.yb25bezd.calculos.modelo303.criteriocaja.CalcularBiSujPas303;
import net.bizkaia.yb25bezd.calculos.modelo303.criteriocaja.CalcularCtSujPas303;
import net.bizkaia.yb25bezd.calculos.modelo303.criteriocaja.CalcularSujPas303;

public final class EnsayoCalculos303Bordes {
    private static final class Caso {
        final String nombre;
        final String entradas;
        Caso(String nombre, String entradas) { this.nombre = nombre; this.entradas = entradas; }
    }

    private static String csv(String valor) { return "\"" + valor.replace("\"", "\"\"") + "\""; }
    private static BigDecimalBila importe(String valor) { return new BigDecimalBila(valor); }

    private static final String[][] infoCampos = {
        {"50","iaBcBi4"},{"51","iaBcCs4"},{"52","iaBcCd4"},
        {"112","iaBcBi5"},{"113","iaBcCs5"},{"114","iaBcCd5"},
        {"53","iaBcBi10"},{"54","iaBcCs10"},{"55","iaBcCd10"},
        {"56","iaBcBi21"},{"57","iaBcCs21"},{"58","iaBcCd21"},
        {"59","iaBcBi45"},{"60","iaBcCs45"},{"61","iaBcCd45"},
        {"62","iaBcBi"},{"63","iaBcCs"},{"64","iaBcCd"},
        {"68","iaGsBi4"},{"69","iaGsCs4"},{"70","iaGsCd4"},
        {"115","iaGsBi5"},{"116","iaGsCs5"},{"117","iaGsCd5"},
        {"71","iaGsBi10"},{"72","iaGsCs10"},{"73","iaGsCd10"},
        {"74","iaGsBi21"},{"75","iaGsCs21"},{"76","iaGsCd21"},
        {"77","iaGsBi"},{"78","iaGsCs"},{"79","iaGsCd"},
        {"83","iaBiBi4"},{"84","iaBiCs4"},{"85","iaBiCd4"},
        {"86","iaBiBi10"},{"87","iaBiCs10"},{"88","iaBiCd10"},
        {"89","iaBiBi21"},{"90","iaBiCs21"},{"91","iaBiCd21"},
        {"92","iaBiBi"},{"93","iaBiCs"},{"94","iaBiCd"},
        {"65","iaBcBiTot"},{"66","iaBcCsTot"},{"67","iaBcCdTot"},
        {"80","iaGsBiTot"},{"81","iaGsCsTot"},{"82","iaGsCdTot"},
        {"95","iaBiBiTot"},{"96","iaBiCsTot"},{"97","iaBiCdTot"},
        {"98","iaTotBi"},{"99","iaTotCs"},{"100","iaTotCd"}
    };

    private static String propiedadInfo(String codigo) {
        for (String[] par : infoCampos) if (par[0].equals(codigo)) return par[1];
        return null;
    }

    private static BigDecimalBila leerInfo(DeclaracionModelo303 mod, String propiedad) throws Exception {
        String metodo = "get" + Character.toUpperCase(propiedad.charAt(0)) + propiedad.substring(1);
        return (BigDecimalBila) mod.getClass().getMethod(metodo).invoke(mod);
    }

    private static void ejecutarInfo(String nombre, DeclaracionModelo cab, DeclaracionModelo303 mod) throws Exception {
        Class<?> clase = Class.forName("net.bizkaia.yb25bezd.calculos.modelo303.infoadicional.Calcular" + nombre + "303");
        Object instancia = clase.getMethod("getInstance").invoke(null);
        clase.getMethod("ejecutarCalculo", DeclaracionModelo.class, Object.class).invoke(instancia,cab,mod);
    }

    private static void poner(Object entidad, String propiedad, String valor) throws Exception {
        String metodo = "set" + Character.toUpperCase(propiedad.charAt(0)) + propiedad.substring(1);
        Method setter = entidad.getClass().getMethod(metodo, BigDecimalBila.class);
        setter.invoke(entidad, importe(valor));
    }

    private static void entrada(Caso caso, DeclaracionModelo cab, DeclaracionModelo303 mod, DatosEspecificosDeclaracionIVA datos) throws Exception {
        for (String entrada : caso.entradas.split(";")) {
            String[] par = entrada.split("=", 2);
            String clave = par[0], valor = par[1];
            if (clave.equals("aDevolver")) { mod.setADevolver(Boolean.parseBoolean(valor)); continue; }
            if (clave.equals("complementaria")) { mod.setAutComp(Boolean.parseBoolean(valor)); continue; }
            if (clave.equals("devengoManual")) { cab.setDevenManual(Boolean.parseBoolean(valor)); continue; }
            if (clave.equals("criterioCaja")) { datos.setRegimenEspecialCriterioCaja(Boolean.parseBoolean(valor)); continue; }
            if (clave.equals("informacionManual")) { mod.setInfaManual(Boolean.parseBoolean(valor)); continue; }
            if (clave.equals("tributacionCero")) { cab.setMarcaTr0Bizkaia(Boolean.parseBoolean(valor)); continue; }
            if (clave.equals("porBiz")) { cab.setPorBiz(importe(valor)); continue; }
            if (clave.equals("07")) { poner(cab,"rgBi21",valor); continue; }
            if (clave.equals("08")) { poner(cab,"rgCt21",valor); continue; }
            if (clave.equals("05")) { poner(cab,"rgBi10",valor); continue; }
            if (clave.equals("06")) { poner(cab,"rgCt10",valor); continue; }
            if (clave.equals("15")) { poner(cab,"reBi175",valor); continue; }
            if (clave.equals("16")) { poner(cab,"reCt175",valor); continue; }
            if (clave.equals("24")) { poner(cab,"idOi",valor); continue; }
            if (clave.equals("34")) { poner(cab,"cuotaComp",valor); continue; }
            if (clave.equals("35")) { poner(mod,"rsdoRegul",valor); continue; }
            if (clave.equals("44")) { poner(mod,"pagoHidrocarburos",valor); continue; }
            if (clave.equals("45")) { poner(mod,"regCuotas",valor); continue; }
            if (clave.equals("41")) { poner(mod,"acIngAnt",valor); continue; }
            if (clave.equals("42")) { poner(mod,"acDevAnt",valor); continue; }
            if (clave.equals("200")) { poner(mod,"ccBi1",valor); continue; }
            if (clave.equals("201")) { poner(mod,"ccCt1",valor); continue; }
            String info = propiedadInfo(clave);
            if (info != null) { poner(mod,info,valor); continue; }
            throw new IllegalArgumentException(entrada);
        }
    }

    private static void calcular(DeclaracionModelo cab, DeclaracionModelo303 mod) throws Exception {
        CalcularRgCuota1303.<DeclaracionModelo303>getInstance().ejecutarCalculo(cab,mod);
        CalcularRgCuota5303.<DeclaracionModelo303>getInstance().ejecutarCalculo(cab,mod);
        CalcularRgCuota2303.<DeclaracionModelo303>getInstance().ejecutarCalculo(cab,mod);
        CalcularRgCuota3303.<DeclaracionModelo303>getInstance().ejecutarCalculo(cab,mod);
        CalcularReCuota1303.<DeclaracionModelo303>getInstance().ejecutarCalculo(cab,mod);
        CalcularReCuota2303.<DeclaracionModelo303>getInstance().ejecutarCalculo(cab,mod);
        CalcularReCuota3303.<DeclaracionModelo303>getInstance().ejecutarCalculo(cab,mod);
        CalcularReCuota4303.<DeclaracionModelo303>getInstance().ejecutarCalculo(cab,mod);
        CalcularTotalCuotaDev303.<DeclaracionModelo303>getInstance().ejecutarCalculo(cab,mod);
        CalcularTotalDeducir303.<DeclaracionModelo303>getInstance().ejecutarCalculo(cab,mod);
        CalcularDifDevengadoDeducible303.<DeclaracionModelo303>getInstance().ejecutarCalculo(cab,mod);
        CalcularPorcentajeBizkaia303.<DeclaracionModelo303>getInstance().ejecutarCalculo(cab,mod);
        CalcularCuotaBizk303.<DeclaracionModelo303>getInstance().ejecutarCalculo(cab,mod);
        CalcularTotalCuotaResultado303.<DeclaracionModelo303>getInstance().ejecutarCalculo(cab,mod);
        CalcularSinActividad303.<DeclaracionModelo303>getInstance().ejecutarCalculo(cab,mod);
        CalcularCompensarDevolverIngresar303.<DeclaracionModelo303>getInstance().ejecutarCalculo(cab,mod);
        CalcularIngresadoAnt303.<DeclaracionModelo303>getInstance().ejecutarCalculo(cab,mod);
        CalcularDevueltoAnt303.<DeclaracionModelo303>getInstance().ejecutarCalculo(cab,mod);
        CalcularTotalDeuda303.<DeclaracionModelo303>getInstance().ejecutarCalculo(cab,mod);
        CalcularSujPas303.<DeclaracionModelo303>getInstance().ejecutarCalculo(cab,mod);
        CalcularBiSujPas303.<DeclaracionModelo303>getInstance().ejecutarCalculo(cab,mod);
        CalcularCtSujPas303.<DeclaracionModelo303>getInstance().ejecutarCalculo(cab,mod);
        for (String grupo : new String[]{"Bc","Gs","Bi"}) {
            int tasas = 3;
            for (int n = 1; n <= tasas; n++) {
                ejecutarInfo(grupo + "CuotaSopor" + n,cab,mod);
                ejecutarInfo(grupo + "CuotaDedu" + n,cab,mod);
            }
            if (!grupo.equals("Bi")) {
                ejecutarInfo(grupo + "CuotaSopor5",cab,mod);
                ejecutarInfo(grupo + "CuotaDedu5",cab,mod);
            }
            ejecutarInfo(grupo + "TotalBase",cab,mod);
            ejecutarInfo(grupo + "TotalCuotaSopor",cab,mod);
            ejecutarInfo(grupo + "TotalCuotaDedu",cab,mod);
        }
        ejecutarInfo("TotalBase",cab,mod);
        ejecutarInfo("TotalCuotaSopor",cab,mod);
        ejecutarInfo("TotalCuotaDedu",cab,mod);
        ejecutarInfo("PorcentProrrata",cab,mod);
        ejecutarInfo("PorProrrEnt",cab,mod);
        ejecutarInfo("IABaseImpResumen",cab,mod);
        ejecutarInfo("IACuotaResumen",cab,mod);
    }

    private static void salida(List<String> filas, Caso caso, String codigo, BigDecimalBila valor) {
        filas.add(csv(caso.nombre)+","+csv(caso.entradas)+","+csv(codigo)+","+csv(valor.toPlainString()));
    }

    public static void main(String[] args) throws Exception {
        EnsayoFormatosIVA.prepararBases();
        Method tipos = ValidacionesDeclaracion.class.getDeclaredMethod("cargarTiposImpositivosGeneralesIvaDevengado", String.class);
        tipos.setAccessible(true);
        List<Caso> casos = new ArrayList<Caso>();
        casos.add(new Caso("redondeoMitadPositivo", "05=0.05"));
        casos.add(new Caso("redondeoMitadNegativo", "05=-0.05"));
        casos.add(new Caso("recargoMitadPositivo", "15=2.00"));
        casos.add(new Caso("recargoMitadNegativo", "15=-2.00"));
        casos.add(new Caso("territorioFraccionNegativa", "24=123.45;porBiz=34.567"));
        casos.add(new Caso("territorioCero", "07=100.00;tributacionCero=true"));
        casos.add(new Caso("resultadoNegativoCompensar", "24=20.00"));
        casos.add(new Caso("resultadoNegativoDevolver", "24=20.00;aDevolver=true"));
        casos.add(new Caso("complementariaIngreso", "07=100.00;41=20.00;42=3.00;complementaria=true"));
        casos.add(new Caso("complementariaDevolucion", "24=100.00;41=20.00;42=3.00;aDevolver=true;complementaria=true"));
        casos.add(new Caso("complementariaCompensar", "24=100.00;41=20.00;42=3.00;complementaria=true"));
        casos.add(new Caso("complementariaCero", "41=20.00;42=3.00;complementaria=true"));
        casos.add(new Caso("manualDevengo", "07=100.00;08=20.00;devengoManual=true"));
        casos.add(new Caso("criterioCajaSinRegimen", "200=100.00;201=21.00;criterioCaja=false"));
        casos.add(new Caso("criterioCajaConRegimen", "200=100.00;201=21.00;criterioCaja=true"));
        casos.add(new Caso("informacionBordes", "50=0.13;112=-0.10;53=0.05;56=0.05;68=0.13;83=-0.13"));
        casos.add(new Caso("informacionTodasTasas", "50=100.00;112=100.00;53=100.00;56=100.00;59=50.00;62=25.00;68=100.00;115=100.00;71=100.00;74=100.00;77=50.00;83=100.00;86=100.00;89=100.00;92=50.00"));
        casos.add(new Caso("informacionManualGlobal", "50=100.00;51=3.50;52=2.50;informacionManual=true"));
        List<String> filas = new ArrayList<String>();
        filas.add("caso,entradas,casilla,valor");
        for (Caso caso : casos) {
            DatosEspecificosDeclaracionIVA datos = new DatosEspecificosDeclaracionIVA();
            Declarante declarante = new Declarante();
            declarante.setDatosEspecificosDeclaracionIVA(datos);
            DeclaracionModelo cab = new DeclaracionModelo(declarante, new CabeceraDeclaracion());
            cab.setModelo("303"); cab.setEjercicio(2026); cab.setPeriodo("1T");
            cab.setTiposImpositivos((List)tipos.invoke(null,"303"));
            DeclaracionModelo303 mod = new DeclaracionModelo303();
            mod.setTiposImpositivos(ValidacionesDeclaracion303.cargarTiposImpositivosGeneralesInfoAdicional());
            entrada(caso,cab,mod,datos);
            calcular(cab,mod);
            salida(filas,caso,"06",cab.getRgCt10());
            salida(filas,caso,"08",cab.getRgCt21());
            salida(filas,caso,"16",cab.getReCt175());
            salida(filas,caso,"23",cab.getTotCt());
            salida(filas,caso,"30",cab.getIdTot());
            salida(filas,caso,"31",cab.getIdDif());
            salida(filas,caso,"33",cab.getCuotaBiz());
            salida(filas,caso,"36",mod.getResultado());
            salida(filas,caso,"38",mod.getCompensar());
            salida(filas,caso,"39",mod.getDevolver());
            salida(filas,caso,"40",mod.getIngresar());
            salida(filas,caso,"41",mod.getAcIngAnt());
            salida(filas,caso,"42",mod.getAcDevAnt());
            salida(filas,caso,"43",mod.getTotal());
            salida(filas,caso,"200",mod.getCcBi1());
            salida(filas,caso,"201",mod.getCcCt1());
            filas.add(csv(caso.nombre)+","+csv(caso.entradas)+","+csv("tipo")+","+csv(mod.getTipoRes()));
            filas.add(csv(caso.nombre)+","+csv(caso.entradas)+","+csv("sinActividad")+","+csv(Boolean.toString(mod.isSinAct())));
            for (String[] par : infoCampos) salida(filas,caso,par[0],leerInfo(mod,par[1]));
        }
        Files.write(Paths.get(args[0],"calculos303-bordes-java.csv"),filas,StandardCharsets.UTF_8);
        System.out.println("Calculos303Bordes: " + casos.size() + " casos, " + filas.size() + " filas");
        System.exit(0);
    }
}
