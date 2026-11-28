import net.bizkaia.bila.n4li.entidades.CabeceraDeclaracion;
import net.bizkaia.bila.n4li.entidades.Declarante;
import net.bizkaia.bila.n4li.utils.BigDecimalBila;
import net.bizkaia.yb25bezd.calculos.comunes.CalcularCuota;
import net.bizkaia.yb25bezd.calculos.modelo303.resultado.CalcularCompensarDevolverIngresar303;
import net.bizkaia.yb25bezd.calculos.modelo303.resultado.CalcularTotalCuotaResultado303;
import net.bizkaia.yb25bezd.calculos.modelo390.resultado.CalcularCompensarDevolverIngresar390;
import net.bizkaia.yb25bezd.entidades.DeclaracionModelo;
import net.bizkaia.yb25bezd.entidades.DeclaracionModelo303;
import net.bizkaia.yb25bezd.entidades.DeclaracionModelo390;

public final class EnsayoIVA {
    private static BigDecimalBila importe(String valor) {
        return new BigDecimalBila(valor);
    }

    private static void comprobar(String caso, BigDecimalBila real, String esperado) {
        if (real == null || real.compareTo(importe(esperado)) != 0) {
            throw new AssertionError(caso + ": esperado " + esperado + ", obtenido " + real);
        }
        System.out.println(caso + "=" + real.toPlainString());
    }

    public static void main(String[] args) {
        comprobar("cuota_1000_21", CalcularCuota.ejecutarCalculoCuota(importe("1000"), importe("21"), 2), "210.00");
        comprobar("cuota_123_45_21", CalcularCuota.ejecutarCalculoCuota(importe("123.45"), importe("21"), 2), "25.92");

        DeclaracionModelo cabecera = new DeclaracionModelo(new Declarante(), new CabeceraDeclaracion());
        DeclaracionModelo303 trimestral = new DeclaracionModelo303();
        cabecera.setCuotaBiz(importe("210"));
        cabecera.setCuotaComp(importe("0"));
        trimestral.setRsdoRegul(importe("0"));
        trimestral.setPagoHidrocarburos(importe("0"));
        CalcularTotalCuotaResultado303.<DeclaracionModelo303>getInstance().ejecutarCalculo(cabecera, trimestral);
        comprobar("resultado_303_sin_44", trimestral.getResultado(), "210");
        trimestral.setPagoHidrocarburos(importe("5"));
        CalcularTotalCuotaResultado303.<DeclaracionModelo303>getInstance().ejecutarCalculo(cabecera, trimestral);
        comprobar("resultado_303_con_44", trimestral.getResultado(), "205");
        CalcularCompensarDevolverIngresar303.<DeclaracionModelo303>getInstance().ejecutarCalculo(cabecera, trimestral);
        comprobar("ingresar_303", trimestral.getIngresar(), "205");

        DeclaracionModelo390 anual = new DeclaracionModelo390();
        anual.setRes(importe("-20"));
        anual.setADevolver(false);
        CalcularCompensarDevolverIngresar390.<DeclaracionModelo390>getInstance().ejecutarCalculo(cabecera, anual);
        comprobar("compensar_390", anual.getAComp(), "20");
    }
}
