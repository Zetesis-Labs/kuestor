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
import net.bizkaia.yb25bezd.entidades.DeclaracionModelo390;
import net.bizkaia.yb25bezd.entidades.Prorrata;
import net.bizkaia.yb25bezd.calculos.ICalculo;
import net.bizkaia.yb25bezd.validaciones.ValidacionesDeclaracion;
import net.bizkaia.yb25bezd.calculos.modelo390.ivadevengado.CalcularRgCuota1390;
import net.bizkaia.yb25bezd.calculos.modelo390.ivadevengado.CalcularRgCuota2390;
import net.bizkaia.yb25bezd.calculos.modelo390.ivadevengado.CalcularRgCuota3390;
import net.bizkaia.yb25bezd.calculos.modelo390.ivadevengado.CalcularRgCuota5390;
import net.bizkaia.yb25bezd.calculos.modelo390.ivadevengado.CalcularTotalCuotaDev390;
import net.bizkaia.yb25bezd.calculos.modelo390.ivadeducible.CalcularTotalDeducir390;
import net.bizkaia.yb25bezd.calculos.modelo390.otrosdatos.CalcularDifDevengadoDeducible390;
import net.bizkaia.yb25bezd.calculos.modelo390.otrosdatos.CalcularCuotaBizk390;
import net.bizkaia.yb25bezd.calculos.modelo390.otrosdatos.CalcularDifCuotas390;
import net.bizkaia.yb25bezd.calculos.modelo390.otrosdatos.CalcularTotalPorcentaje390;
import net.bizkaia.yb25bezd.calculos.modelo390.resultado.CalcularTotalCuotaResultado390;
import net.bizkaia.yb25bezd.calculos.modelo390.resultado.CalcularSinActividad390;
import net.bizkaia.yb25bezd.calculos.modelo390.resultado.CalcularCompensarDevolverIngresar390;
import net.bizkaia.yb25bezd.calculos.modelo390.resultado.CalcularIngresadoAnt390;
import net.bizkaia.yb25bezd.calculos.modelo390.resultado.CalcularDevueltoAnt390;
import net.bizkaia.yb25bezd.calculos.modelo390.resultado.CalcularTotalDeuda390;
import net.bizkaia.yb25bezd.calculos.modelo390.infoadicional.CalcularPorcentajeDetalleProrrata390;

public final class EnsayoCalculos390Bordes {
    private static final class Caso {
        final String nombre;
        final String entradas;
        Caso(String nombre, String entradas) { this.nombre = nombre; this.entradas = entradas; }
    }

    private static String csv(String valor) { return "\"" + valor.replace("\"", "\"\"") + "\""; }
    private static BigDecimalBila n(String valor) { return new BigDecimalBila(valor); }

    private static void poner(Caso caso, DeclaracionModelo cab, DeclaracionModelo390 mod) {
        for (String entrada : caso.entradas.split(";")) {
            String[] par = entrada.split("=", 2);
            if (par.length != 2) throw new IllegalArgumentException(entrada);
            String clave = par[0], valor = par[1];
            if (clave.equals("20")) { cab.setRgBi4(n(valor)); continue; }
            if (clave.equals("22")) { cab.setRgBi10(n(valor)); continue; }
            if (clave.equals("24")) { cab.setRgBi21(n(valor)); continue; }
            if (clave.equals("25")) { cab.setRgCt21(n(valor)); continue; }
            if (clave.equals("60")) { mod.setIdOi(n(valor)); continue; }
            if (clave.equals("62")) { cab.setIdIm(n(valor)); continue; }
            if (clave.equals("63")) { cab.setIdAi(n(valor)); continue; }
            if (clave.equals("64")) { cab.setIdRe(n(valor)); continue; }
            if (clave.equals("97")) { cab.setCuotaComp(n(valor)); continue; }
            if (clave.equals("99")) { mod.setIngDfb(n(valor)); continue; }
            if (clave.equals("100")) { mod.setDevDfb(n(valor)); continue; }
            if (clave.equals("115")) { mod.setAcIngAnt(n(valor)); continue; }
            if (clave.equals("116")) { mod.setAcDevAnt(n(valor)); continue; }
            if (clave.equals("88")) { cab.setPorBiz(n(valor)); continue; }
            if (clave.equals("tributacionCero")) { cab.setMarcaTr0Bizkaia(Boolean.parseBoolean(valor)); continue; }
            if (clave.equals("devolucion")) { mod.setADevolver(Boolean.parseBoolean(valor)); continue; }
            if (clave.equals("complementaria")) { mod.setAutComp(Boolean.parseBoolean(valor)); continue; }
            if (clave.equals("grupo")) { mod.setMrRdmGr(Boolean.parseBoolean(valor)); continue; }
            if (clave.equals("devengoManual")) { cab.setDevenManual(Boolean.parseBoolean(valor)); continue; }
            throw new IllegalArgumentException(entrada);
        }
    }

    private static void calcular(DeclaracionModelo cab, DeclaracionModelo390 mod) {
        CalcularRgCuota1390.<DeclaracionModelo390>getInstance().ejecutarCalculo(cab,mod);
        CalcularRgCuota5390.<DeclaracionModelo390>getInstance().ejecutarCalculo(cab,mod);
        CalcularRgCuota2390.<DeclaracionModelo390>getInstance().ejecutarCalculo(cab,mod);
        CalcularRgCuota3390.<DeclaracionModelo390>getInstance().ejecutarCalculo(cab,mod);
        CalcularTotalCuotaDev390.<DeclaracionModelo390>getInstance().ejecutarCalculo(cab,mod);
        CalcularTotalDeducir390.<DeclaracionModelo390>getInstance().ejecutarCalculo(cab,mod);
        CalcularDifDevengadoDeducible390.<DeclaracionModelo390>getInstance().ejecutarCalculo(cab,mod);
        CalcularCuotaBizk390.<DeclaracionModelo390>getInstance().ejecutarCalculo(cab,mod);
        CalcularDifCuotas390.<DeclaracionModelo390>getInstance().ejecutarCalculo(cab,mod);
        CalcularTotalCuotaResultado390.<DeclaracionModelo390>getInstance().ejecutarCalculo(cab,mod);
        CalcularSinActividad390.<DeclaracionModelo390>getInstance().ejecutarCalculo(cab,mod);
        CalcularCompensarDevolverIngresar390.<DeclaracionModelo390>getInstance().ejecutarCalculo(cab,mod);
        CalcularIngresadoAnt390.<DeclaracionModelo390>getInstance().ejecutarCalculo(cab,mod);
        CalcularDevueltoAnt390.<DeclaracionModelo390>getInstance().ejecutarCalculo(cab,mod);
        CalcularTotalDeuda390.<DeclaracionModelo390>getInstance().ejecutarCalculo(cab,mod);
        CalcularTotalPorcentaje390.<DeclaracionModelo390>getInstance().ejecutarCalculo(cab,mod);
    }

    private static void fila(List<String> filas, Caso caso, String codigo, BigDecimalBila valor) {
        filas.add(csv(caso.nombre) + "," + csv(caso.entradas) + "," + csv(codigo) + "," + csv(valor.redondear(2).toString()));
    }

    private static void calcularInfo(List<String> filas, Caso caso) throws Exception {
        Declarante decl = new Declarante();
        decl.setDatosEspecificosDeclaracionIVA(new DatosEspecificosDeclaracionIVA());
        CabeceraDeclaracion periodo = new CabeceraDeclaracion();
        periodo.setIdModelo("390"); periodo.setIdEjercicio(2025); periodo.setIdPeriodo("0A");
        DeclaracionModelo cab = new DeclaracionModelo(decl,periodo);
        DeclaracionModelo390 mod = new DeclaracionModelo390();
        Method tipos = net.bizkaia.yb25bezd.validaciones.ValidacionesDeclaracion390.class.getDeclaredMethod("cargarTiposImpositivosGeneralesInfoAdicional");
        tipos.setAccessible(true);
        mod.setTiposImpositivos((List)tipos.invoke(null));
        String[] codigos = {"142","134","145","148","160","196","163","166","175","227","178","181"};
        String[] nombres = {"IaBcBi4","IaBcBi5","IaBcBi10","IaBcBi21","IaGsBi4","IaGsBi5","IaGsBi10","IaGsBi21","IaBiBi4","IaBiBi5","IaBiBi10","IaBiBi21"};
        for (String entrada : caso.entradas.split(";")) {
            String[] par = entrada.split("=", 2);
            if (par[0].equals("manual")) { mod.setInfaManual(Boolean.parseBoolean(par[1])); continue; }
            boolean encontrada = false;
            for (int i = 0; i < codigos.length; i++) {
                if (!par[0].equals(codigos[i])) continue;
                mod.getClass().getMethod("set" + nombres[i], BigDecimalBila.class).invoke(mod, n(par[1]));
                encontrada = true;
                break;
            }
            if (!encontrada) throw new IllegalArgumentException(entrada);
        }
        String paquete = "net.bizkaia.yb25bezd.calculos.modelo390.infoadicional.Calcular";
        for (String prefijo : new String[]{"Bc", "Gs", "Bi"}) {
            for (String clase : new String[]{"CuotaSopor", "CuotaDedu"}) {
                for (String indice : new String[]{"1", "5", "2", "3"}) {
                    Class<?> tipo = Class.forName(paquete + prefijo + clase + indice + "390");
                    ((ICalculo)tipo.getMethod("getInstance").invoke(null)).ejecutarCalculo(cab,mod);
                }
            }
            for (String clase : new String[]{"TotalBase", "TotalCuotaSopor", "TotalCuotaDedu"}) {
                Class<?> tipo = Class.forName(paquete + prefijo + clase + "390");
                ((ICalculo)tipo.getMethod("getInstance").invoke(null)).ejecutarCalculo(cab,mod);
            }
        }
        for (String clase : new String[]{"TotalBase", "TotalCuotaSopor", "TotalCuotaDedu", "IABaseImpResumen", "IACuotaResumen"}) {
            Class<?> tipo = Class.forName(paquete + clase + "390");
            ((ICalculo)tipo.getMethod("getInstance").invoke(null)).ejecutarCalculo(cab,mod);
        }
        String[] salidaCodigos = {"143","135","146","149","144","136","147","150","157","158","159",
            "161","197","164","167","162","198","165","168","172","173","174",
            "176","228","179","182","177","229","180","183","187","188","189","190","191","192"};
        String[] getters = {"IaBcCs4","IaBcCs5","IaBcCs10","IaBcCs21","IaBcCd4","IaBcCd5","IaBcCd10","IaBcCd21","IaBcBiTot","IaBcCsTot","IaBcCdTot",
            "IaGsCs4","IaGsCs5","IaGsCs10","IaGsCs21","IaGsCd4","IaGsCd5","IaGsCd10","IaGsCd21","IaGsBiTot","IaGsCsTot","IaGsCdTot",
            "IaBiCs4","IaBiCs5","IaBiCs10","IaBiCs21","IaBiCd4","IaBiCd5","IaBiCd10","IaBiCd21","IaBiBiTot","IaBiCsTot","IaBiCdTot","IaTotBi","IaTotCs","IaTotCd"};
        for (int i = 0; i < salidaCodigos.length; i++) {
            BigDecimalBila valor = (BigDecimalBila)mod.getClass().getMethod("get" + getters[i]).invoke(mod);
            fila(filas,caso,salidaCodigos[i],valor);
        }
        fila(filas,caso,"resumenBase",cab.getIaTbiPan());
        fila(filas,caso,"resumenCuota",cab.getIaTctPan());
    }

    public static void main(String[] args) throws Exception {
        EnsayoFormatosIVA.prepararBases();
        Method tipos = ValidacionesDeclaracion.class.getDeclaredMethod("cargarTiposImpositivosGeneralesIvaDevengado", String.class);
        tipos.setAccessible(true);
        List<String> filas = new ArrayList<String>();
        filas.add("caso,entradas,codigo,valor");
        Caso[] casos = new Caso[]{
            new Caso("base", "24=1000.00;60=30.00;97=5.00;99=100.00"),
            new Caso("cuota_medio_centro", "24=0.03"),
            new Caso("cuota_bajo_centro", "24=0.02"),
            new Caso("cuota_negativa_centro", "24=-0.03"),
            new Caso("cuota_negativa_bajo", "24=-0.02"),
            new Caso("base_cero", "24=0.00"),
            new Caso("deduccion_negativa", "60=20.00"),
            new Caso("devolucion", "60=20.00;devolucion=true"),
            new Caso("compensacion_previa", "24=1000.00;97=50.00;99=100.00;100=10.00"),
            new Caso("complementaria_ingreso", "24=1000.00;115=20.00;116=2.00;complementaria=true"),
            new Caso("complementaria_devolucion", "60=20.00;115=3.00;116=30.00;devolucion=true;complementaria=true"),
            new Caso("grupo", "24=1000.00;grupo=true"),
            new Caso("territorio_34567", "24=1000.00;88=34.567"),
            new Caso("territorio_0", "24=1000.00;88=0.000;tributacionCero=true"),
            new Caso("manual_cuota", "24=1000.00;25=200.00;devengoManual=true"),
            new Caso("base_tipo_4", "20=100.00"),
            new Caso("base_tipo_10", "22=100.00"),
            new Caso("varias_deducciones", "24=1000.00;60=10.00;62=20.00;63=30.00;64=40.00"),
        };
        for (Caso caso : casos) {
            Declarante decl = new Declarante();
            decl.setDatosEspecificosDeclaracionIVA(new DatosEspecificosDeclaracionIVA());
            CabeceraDeclaracion periodo = new CabeceraDeclaracion();
            periodo.setIdModelo("390"); periodo.setIdEjercicio(2025); periodo.setIdPeriodo("0A");
            DeclaracionModelo cab = new DeclaracionModelo(decl,periodo);
            cab.setModelo("390"); cab.setEjercicio(2025); cab.setPorBiz(n("100.000"));
            cab.setTiposImpositivos((List)tipos.invoke(null,"390"));
            DeclaracionModelo390 mod = new DeclaracionModelo390();
            poner(caso,cab,mod);
            calcular(cab,mod);
            fila(filas,caso,"21",cab.getRgCt4());
            fila(filas,caso,"23",cab.getRgCt10());
            fila(filas,caso,"25",cab.getRgCt21());
            fila(filas,caso,"48",cab.getTotCt());
            fila(filas,caso,"66",cab.getIdTot());
            fila(filas,caso,"95",cab.getIdDif());
            fila(filas,caso,"96",cab.getCuotaBiz());
            fila(filas,caso,"98",mod.getCtaDif());
            fila(filas,caso,"110",mod.getRes());
            fila(filas,caso,"112",mod.getAComp());
            fila(filas,caso,"113",mod.getADev());
            fila(filas,caso,"114",mod.getAIng());
            fila(filas,caso,"115",mod.getAcIngAnt());
            fila(filas,caso,"116",mod.getAcDevAnt());
            fila(filas,caso,"117",mod.getTotDt());
            filas.add(csv(caso.nombre) + "," + csv(caso.entradas) + ",tipo," + csv(mod.getTipoRes()));
        }
        for (Caso caso : new Caso[]{
            new Caso("prorrata_cero", "total=0.00;derecho=0.00"),
            new Caso("prorrata_sin_derecho", "total=100.00;derecho=0.00"),
            new Caso("prorrata_tercio", "total=100.00;derecho=33.33"),
            new Caso("prorrata_supera_cien", "total=100.00;derecho=101.00"),
            new Caso("prorrata_completa", "total=100.00;derecho=100.00"),
            new Caso("prorrata_minima", "total=0.03;derecho=0.01"),
        }) {
            String[] entradas = caso.entradas.split(";");
            Prorrata p = new Prorrata();
            p.setImpTot(n(entradas[0].split("=")[1]));
            p.setImpDed(n(entradas[1].split("=")[1]));
            CalcularPorcentajeDetalleProrrata390.<Prorrata>getInstance().ejecutarCalculo(null,p);
            filas.add(csv(caso.nombre) + "," + csv(caso.entradas) + ",T01," + csv(Integer.toString(p.getPorc())));
        }
        for (Caso caso : new Caso[]{
            new Caso("info_tres_grupos", "142=100.01;134=50.05;145=30.03;148=20.02;160=11.11;196=22.22;163=33.33;166=44.44;175=1.01;227=2.02;178=3.03;181=4.04"),
            new Caso("info_redondeo_positivo", "142=0.13;134=0.10;145=0.05;148=0.03"),
            new Caso("info_redondeo_negativo", "142=-0.13;134=-0.10;145=-0.05;148=-0.03"),
            new Caso("info_manual", "142=100.00;160=100.00;175=100.00;manual=true")
        }) calcularInfo(filas,caso);
        Files.write(Paths.get(args[0], "calculos390-bordes-java.csv"), String.join("\n",filas).concat("\n").getBytes(StandardCharsets.UTF_8));
        System.out.println("Calculos390Bordes: " + casos.length + " casos, " + filas.size() + " filas");
    }
}
