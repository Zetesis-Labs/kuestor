import java.lang.reflect.Method;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Paths;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.HashMap;
import java.util.List;
import java.util.Properties;
import net.bizkaia.bila.n4li.entidades.CondicionesConsultas;
import net.bizkaia.bila.n4li.entidades.CabeceraDeclaracion;
import net.bizkaia.bila.n4li.entidades.Declarante;
import net.bizkaia.bila.n4li.entidades.DatosEspecificosDeclaracionIVA;
import net.bizkaia.bila.n4li.idioma.LocaleAplicacion;
import net.bizkaia.bila.n4li.utils.BigDecimalBila;
import net.bizkaia.bila.n4li.utils.MensajesResourceBundle;
import net.bizkaia.bila.n4li.gestores.gestorErrores.entidades.ValidationError;
import net.bizkaia.yb25bezd.entidades.DeclaracionModelo;
import net.bizkaia.yb25bezd.entidades.DeclaracionModelo390;
import net.bizkaia.yb25bezd.entidades.DeclaracionModeloFacturas;
import net.bizkaia.yb25bezd.entidades.Prorrata;
import net.bizkaia.yb25bezd.persistencia.PersistenceService;
import net.bizkaia.yb25bezd.negocio.interfaces.impl.DeclaracionModeloNegocioImp;
import net.bizkaia.yb25bezd.calculos.modelo390.CalculosDeclaracionModelo390;
import net.bizkaia.yb25bezd.calculos.modelo390.CalculosProrratasModelo390;
import net.bizkaia.yb25bezd.calculos.TipoCalculo;
import net.bizkaia.yb25bezd.calculos.modelo390.infoadicional.CalcularProrratas390;
import net.bizkaia.yb25bezd.calculos.modelo390.infoadicional.CalcularProrratasAviso390;
import net.bizkaia.yb25bezd.calculos.modelo390.facturas.CalcularTextoFacturasResumen390;
import net.bizkaia.yb25bezd.calculos.modelo390.opsespec.CalcularTextoSubvencionesResumen390;
import net.bizkaia.yb25bezd.calculos.modelo390.opsespec.CalcularVolOperacionesResumen390;
import net.bizkaia.yb25bezd.calculos.modelo390.otrosdatos.CalcularPorcentajeBizkaia390;
import net.bizkaia.yb25bezd.calculos.modelo390.resultado.CalcularAutoliquidadcion390;
import net.bizkaia.yb25bezd.calculos.modelo390.resultado.CalcularTipoDeclaracion390;

public final class EnsayoCalculos390Estado {
    private static BigDecimalBila n(String valor) { return new BigDecimalBila(valor); }
    private static String csv(String valor) { return "\"" + valor.replace("\"", "\"\"") + "\""; }
    private static void fila(List<String> filas, String caso, String campo, Object valor) {
        filas.add(csv(caso) + "," + csv(campo) + "," + csv(String.valueOf(valor)));
    }
    private static DeclaracionModelo cabecera() {
        Declarante decl = new Declarante();
        decl.setDatosEspecificosDeclaracionIVA(new DatosEspecificosDeclaracionIVA());
        CabeceraDeclaracion cab = new CabeceraDeclaracion();
        cab.setIdModelo("390"); cab.setIdEjercicio(2025); cab.setIdPeriodo("0A");
        return new DeclaracionModelo(decl, cab);
    }
    public static void main(String[] args) throws Exception {
        EnsayoFormatosIVA.prepararBases();
        new DeclaracionModeloNegocioImp().crearTablasModeloUsuario();
        LocaleAplicacion.setIdioma("ES");
        List<String> filas = new ArrayList<String>();
        filas.add("caso,campo,valor");
        for (boolean emitidas : new boolean[]{false,true}) {
            for (boolean recibidas : new boolean[]{false,true}) {
                DeclaracionModelo cab = cabecera();
                DeclaracionModelo390 mod = new DeclaracionModelo390();
                DeclaracionModeloFacturas fact = new DeclaracionModeloFacturas();
                fact.setExEm(emitidas); fact.setExRec(recibidas);
                CalcularTextoFacturasResumen390.getInstance().ejecutarCalculoConList(cab,Arrays.<Object>asList(mod,fact));
                fila(filas,"facturas_"+emitidas+"_"+recibidas,"texto",mod.getFactPan());
            }
        }
        for (String caso : new String[]{"cero","subvencion","otras","volumen"}) {
            DeclaracionModelo cab = cabecera();
            DeclaracionModelo390 mod = new DeclaracionModelo390();
            if (caso.equals("subvencion")) mod.setOeSubvExplo(n("0.01"));
            if (caso.equals("otras")) mod.setOeOtrasSinDedu(n("-0.01"));
            if (caso.equals("volumen")) mod.setOeTotal(n("123.45"));
            CalcularTextoSubvencionesResumen390.getInstance().ejecutarCalculo(cab,mod);
            CalcularVolOperacionesResumen390.getInstance().ejecutarCalculo(cab,mod);
            fila(filas,caso,"subvenciones",mod.getExSubPan());
            fila(filas,caso,"volumen",mod.getVolOperPan().redondear(2));
        }
        for (String caso : new String[]{"cero","parcial","forzar_cero"}) {
            DeclaracionModelo cab = cabecera();
            cab.setPorBiz(caso.equals("parcial") ? n("34.567") : n("0.000"));
            cab.setMarcaTr0Bizkaia(caso.equals("forzar_cero"));
            CalcularPorcentajeBizkaia390.getInstance().ejecutarCalculo(cab,new DeclaracionModelo390());
            fila(filas,caso,"porBiz",cab.getPorBiz());
        }
        for (boolean inicial : new boolean[]{false,true}) {
            for (boolean cabeceraComp : new boolean[]{false,true}) {
                DeclaracionModelo cab = cabecera();
                DeclaracionModelo390 mod = new DeclaracionModelo390();
                CabeceraDeclaracion cabecera = new CabeceraDeclaracion();
                mod.setAutComp(inicial);
                cabecera.setIdTipoDeclaracion(cabeceraComp ? 2 : 1);
                CalcularAutoliquidadcion390.getInstance().ejecutarCalculoConList(cab,Arrays.<Object>asList(cabecera,mod));
                CalcularTipoDeclaracion390.getInstance().ejecutarCalculoConList(cab,Arrays.<Object>asList(cabecera,mod));
                String caso = "complementaria_"+inicial+"_"+cabeceraComp;
                fila(filas,caso,"autComp",mod.isAutComp());
                fila(filas,caso,"tipo",cabecera.getTipoDeclaracion());
                fila(filas,caso,"marca",cabecera.getComplementaria());
                fila(filas,caso,"id",cabecera.getIdTipoDeclaracion());
            }
        }
        String[] codigos = {"marcarGnal","desmarcarGnal","marcarEsp","desmarcarEsp"};
        String[] prefijos = {"declaracion390.prGnal","declaracion390.prGnal","declaracion390.prEsp","declaracion390.prEsp"};
        MensajesResourceBundle mensajes = new MensajesResourceBundle("net.bizkaia.bila.n4li.recursos.messages","net.bizkaia.yb25bezd.recursos.messages","ES");
        for (int i=0; i<codigos.length; i++) {
            DeclaracionModelo cab = cabecera();
            DeclaracionModelo390 mod = new DeclaracionModelo390();
            mod.setPrGnal(true); mod.setPrEsp(true);
            ValidationError aviso = new ValidationError();
            aviso.setErrorText(mensajes.obtenerMensajePorCodigo(prefijos[i],new Object[0])+": "+mensajes.obtenerMensajePorCodigo("error.prorrata."+codigos[i],new Object[0]));
            CalcularProrratasAviso390.getInstance().ejecutarCalculoConList(cab,Arrays.<Object>asList(mod,Arrays.asList(aviso)));
            fila(filas,"aviso_"+codigos[i],"general",mod.isPrGnal());
            fila(filas,"aviso_"+codigos[i],"especial",mod.isPrEsp());
        }
        Method construir = EnsayoFormatosIVA.class.getDeclaredMethod("construir",java.nio.file.Path.class,Properties.class,String.class,int.class,long.class);
        construir.setAccessible(true);
        for (boolean general : new boolean[]{false,true}) {
            long id = general ? 93002 : 93001;
            Properties entrada = new Properties();
            entrada.setProperty("prorrata1.cnae","0000");
            entrada.setProperty("prorrata1.actividad","ENSAYO");
            entrada.setProperty("prorrata1.tipo","G");
            construir.invoke(null,Paths.get(args[0]),entrada,"390",2025,id);
            DeclaracionModelo cab = cabecera(); cab.setId(id);
            DeclaracionModelo390 mod = new DeclaracionModelo390(); mod.setPrGnal(general);
            CalcularProrratas390.getInstance().ejecutarCalculo(cab,mod);
            ArrayList<Long> valores = new ArrayList<Long>(); valores.add(id);
            ArrayList<CondicionesConsultas> filtro = new ArrayList<CondicionesConsultas>();
            filtro.add(new CondicionesConsultas(valores,"IDENTIFICADOR_DECLARACION","IGUAL",""));
            List restantes = (List)PersistenceService.getInstance().read("DATOS_PRORRATAS",filtro,new ArrayList<String>(),new HashMap(),new Prorrata());
            fila(filas,"prorratas_"+general,"filas",restantes.size());
        }
        fila(filas,"cuota_orquestador","123.45x21",CalculosDeclaracionModelo390.calcularCuotaPartida(n("123.45"),n("100"),n("21")).redondear(2));
        fila(filas,"cuota_orquestador","-123.45x21",CalculosDeclaracionModelo390.calcularCuotaPartida(n("-123.45"),n("100"),n("21")).redondear(2));
        fila(filas,"cuota_orquestador","0.03x21",CalculosDeclaracionModelo390.calcularCuotaPartida(n("0.03"),n("100"),n("21")).redondear(2));
        fila(filas,"cuota_orquestador","123.50x21",CalculosDeclaracionModelo390.calcularCuotaPartida(n("123.50"),n("100"),n("21")).redondear(2));
        DeclaracionModelo cabOrquestador = cabecera();
        DeclaracionModelo390 modOrquestador = new DeclaracionModelo390();
        modOrquestador.setOeSubvCapi(n("0.01"));
        CalculosDeclaracionModelo390.getInstance().calcular(cabOrquestador,modOrquestador,TipoCalculo.OPSESPEC_TEXTO_SUBVENCIONES_RESUMEN_390);
        fila(filas,"despacho_declaracion","subvenciones",modOrquestador.getExSubPan());
        Prorrata prorrataOrquestador = new Prorrata();
        prorrataOrquestador.setImpTot(n("100.00"));
        prorrataOrquestador.setImpDed(n("33.33"));
        CalculosProrratasModelo390.getInstance().calcular(cabOrquestador,prorrataOrquestador,TipoCalculo.INFOADICIONAL_PORCENT_DETALLEPRORRATA_390);
        fila(filas,"despacho_prorrata","porcentaje",prorrataOrquestador.getPorc());
        Files.write(Paths.get(args[0],"calculos390-estado-java.csv"),String.join("\n",filas).concat("\n").getBytes(StandardCharsets.UTF_8));
        System.out.println("Calculos390Estado: "+(filas.size()-1)+" observaciones");
        System.exit(0);
    }
}
