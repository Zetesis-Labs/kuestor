import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Paths;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;
import net.bizkaia.bila.n4li.entidades.CabeceraDeclaracion;
import net.bizkaia.bila.n4li.entidades.Declarante;
import net.bizkaia.bila.n4li.entidades.DatosEspecificosDeclaracionIVA;
import net.bizkaia.bila.n4li.idioma.LocaleAplicacion;
import net.bizkaia.bila.n4li.utils.BigDecimalBila;
import net.bizkaia.yb25bezd.entidades.DeclaracionModelo;
import net.bizkaia.yb25bezd.entidades.DeclaracionModelo303;
import net.bizkaia.yb25bezd.calculos.modelo303.infoadicional.CalcularIABaseImpResumen303;
import net.bizkaia.yb25bezd.calculos.modelo303.infoadicional.CalcularIACuotaResumen303;
import net.bizkaia.yb25bezd.calculos.modelo303.resultado.CalcularAutoliquidadcion303;
import net.bizkaia.yb25bezd.calculos.modelo303.resultado.CalcularTipoDeclaracion303;

public final class EnsayoCalculos303Estado {
    private static BigDecimalBila n(String valor) { return new BigDecimalBila(valor); }
    private static String csv(String valor) { return "\"" + valor.replace("\"", "\"\"") + "\""; }
    private static void fila(List<String> filas,String caso,String campo,Object valor) {
        filas.add(csv(caso)+","+csv(campo)+","+csv(String.valueOf(valor)));
    }
    private static DeclaracionModelo cabecera() {
        Declarante decl = new Declarante();
        decl.setDatosEspecificosDeclaracionIVA(new DatosEspecificosDeclaracionIVA());
        CabeceraDeclaracion cab = new CabeceraDeclaracion();
        cab.setIdModelo("303"); cab.setIdEjercicio(2026); cab.setIdPeriodo("1T");
        return new DeclaracionModelo(decl,cab);
    }
    public static void main(String[] args) throws Exception {
        EnsayoFormatosIVA.prepararBases();
        LocaleAplicacion.setIdioma("ES");
        List<String> filas = new ArrayList<String>();
        filas.add("caso,campo,valor");
        for (String caso : new String[]{"cero","importes","signo"}) {
            DeclaracionModelo cab = cabecera();
            DeclaracionModelo303 mod = new DeclaracionModelo303();
            if (caso.equals("importes")) { mod.setIaTotBi(n("123.45")); mod.setIaTotCd(n("6.78")); }
            if (caso.equals("signo")) { mod.setIaTotBi(n("-1.23")); mod.setIaTotCd(n("-0.45")); }
            CalcularIABaseImpResumen303.getInstance().ejecutarCalculo(cab,mod);
            CalcularIACuotaResumen303.getInstance().ejecutarCalculo(cab,mod);
            fila(filas,caso,"base",cab.getIaTbiPan().redondear(2));
            fila(filas,caso,"cuota",cab.getIaTctPan().redondear(2));
        }
        for (boolean inicial : new boolean[]{false,true}) {
            for (boolean cabeceraComp : new boolean[]{false,true}) {
                DeclaracionModelo cab = cabecera();
                DeclaracionModelo303 mod = new DeclaracionModelo303();
                CabeceraDeclaracion cabecera = new CabeceraDeclaracion();
                mod.setAutComp(inicial);
                cabecera.setIdTipoDeclaracion(cabeceraComp ? 2 : 1);
                CalcularAutoliquidadcion303.getInstance().ejecutarCalculoConList(cab,Arrays.<Object>asList(cabecera,mod));
                CalcularTipoDeclaracion303.getInstance().ejecutarCalculoConList(cab,Arrays.<Object>asList(cabecera,mod));
                String caso = "complementaria_"+inicial+"_"+cabeceraComp;
                fila(filas,caso,"autComp",mod.isAutComp());
                fila(filas,caso,"tipo",cabecera.getTipoDeclaracion());
                fila(filas,caso,"marca",cabecera.getComplementaria());
                fila(filas,caso,"id",cabecera.getIdTipoDeclaracion());
            }
        }
        Files.write(Paths.get(args[0],"calculos303-estado-java.csv"),String.join("\n",filas).concat("\n").getBytes(StandardCharsets.UTF_8));
        System.out.println("Calculos303Estado: "+(filas.size()-1)+" observaciones");
        System.exit(0);
    }
}
