import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Paths;
import java.util.ArrayList;
import java.util.List;
import java.util.Map;
import java.util.HashMap;
import java.lang.reflect.Method;
import net.bizkaia.bila.n4li.entidades.CabeceraDeclaracion;
import net.bizkaia.bila.n4li.entidades.Declarante;
import net.bizkaia.bila.n4li.entidades.Actividad;
import net.bizkaia.bila.n4li.gestores.gestorErrores.entidades.ListaErrores;
import net.bizkaia.bila.n4li.entidades.DatosEspecificosDeclaracionIVA;
import net.bizkaia.bila.n4li.utils.BigDecimalBila;
import net.bizkaia.yb25bezd.entidades.DeclaracionModelo;
import net.bizkaia.yb25bezd.entidades.DeclaracionModelo390;
import net.bizkaia.yb25bezd.entidades.DeclaracionModeloFacturas;
import net.bizkaia.yb25bezd.entidades.Prorrata;
import net.bizkaia.yb25bezd.entidades.ErrorValidacion;
import net.bizkaia.yb25bezd.persistencia.PersistenceService;
import net.bizkaia.yb25bezd.negocio.interfaces.impl.DeclaracionModeloNegocioImp;
import net.bizkaia.yb25bezd.validaciones.ValidacionesDeclaracion390;
import net.bizkaia.yb25bezd.validaciones.ValidacionesDeclaracion;
import net.bizkaia.yb25bezd.validaciones.general.ValidacionesFacturas390;

public final class EnsayoValidaciones390 {
    private static final List<String> filas = new ArrayList<String>();

    private static BigDecimalBila n(String valor) { return new BigDecimalBila(valor); }

    private static String csv(String valor) { return "\"" + valor.replace("\"", "\"\"") + "\""; }

    private static DeclaracionModelo cabecera() {
        Declarante declarante = new Declarante();
        declarante.setDatosEspecificosDeclaracionIVA(new DatosEspecificosDeclaracionIVA());
        CabeceraDeclaracion periodo = new CabeceraDeclaracion();
        periodo.setIdModelo("390");
        periodo.setIdPeriodo("0A");
        DeclaracionModelo cabecera = new DeclaracionModelo(declarante, periodo);
        cabecera.setEjercicio(2025);
        cabecera.setPorBiz(n("100.000"));
        return cabecera;
    }

    private static void registrar(String caso, String grupo, List<ErrorValidacion> errores) {
        if (errores.isEmpty()) {
            filas.add(csv(caso) + "," + csv(grupo) + ",ninguno,,,");
        }
        for (ErrorValidacion error : errores) {
            String nivel = error.getPrefijo().startsWith("ERROR_") ? "error" : "aviso";
            filas.add(csv(caso) + "," + csv(grupo) + "," + csv(nivel) + "," + csv(error.getError()) + "," + csv(error.getPropiedad() == null ? "" : error.getPropiedad()) + "," + csv(error.getParametro() == null ? "" : error.getParametro()));
        }
    }

    private static void registrarPrivado(String caso, String grupo, DeclaracionModelo cab, DeclaracionModelo390 mod, String metodo, Class<?>[] tipos, Object[] argumentos) throws Exception {
        List<ErrorValidacion> errores = ValidacionesDeclaracion390.validarProrrataEspecial(mod, cab, false);
        Method m = ValidacionesDeclaracion390.class.getDeclaredMethod(metodo, tipos);
        m.setAccessible(true);
        m.invoke(null, argumentos);
        registrar(caso, grupo, errores);
    }

    private static void registrarFacturas(String caso, DeclaracionModelo cab, DeclaracionModelo390 mod, DeclaracionModeloFacturas facturas) {
        Map<String, Object> datos = new HashMap<String, Object>();
        datos.put("DeclaracionModelo390", mod);
        datos.put("DeclaracionModeloFacturas", facturas);
        registrar(caso, "facturas", ValidacionesFacturas390.validarFactura(datos, cab, false));
    }

    private static void registrarProrratas(String caso, long id, boolean general, boolean especial, String... tipos) {
        DeclaracionModelo cab = cabecera();
        cab.setId(id);
        DeclaracionModelo390 mod = new DeclaracionModelo390();
        mod.setPrGnal(general);
        mod.setPrEsp(especial);
        for (int i = 0; i < tipos.length; i++) {
            Prorrata fila = new Prorrata();
            fila.setId(id);
            fila.setOrden(i + 1);
            fila.setTipo(tipos[i]);
            fila.setCnae("0000");
            fila.setActividad("ENSAYO");
            PersistenceService.getInstance().create("DATOS_PRORRATAS", fila);
        }
        registrar(caso, "prorratas_bd", ValidacionesDeclaracion390.validarInfoAdicional(mod, cab, false, false));
    }

    private static void registrarInfo(String caso, String... valores) throws Exception {
        DeclaracionModelo cab = cabecera();
        cab.setId(92000 + filas.size());
        DeclaracionModelo390 mod = new DeclaracionModelo390();
        for (String valor : valores) {
            String[] par = valor.split("=", 2);
            mod.getClass().getMethod("set" + par[0], BigDecimalBila.class).invoke(mod, n(par[1]));
        }
        registrar(caso, "info_completa", ValidacionesDeclaracion390.validarInfoAdicional(mod, cab, false, false));
    }

    private static void registrarCaja(String caso, boolean regimen, boolean destinatario, String baseSujeto, String cuotaSujeto, String baseDestinatario, String cuotaDestinatario) {
        DeclaracionModelo cab = cabecera();
        cab.getDeclarante().getDatosEspecificosDeclaracionIVA().setRegimenEspecialCriterioCaja(regimen);
        DeclaracionModelo390 mod = new DeclaracionModelo390();
        mod.setCcDest(destinatario);
        mod.setCcBi1(n(baseSujeto)); mod.setCcCt1(n(cuotaSujeto));
        mod.setCcBi2(n(baseDestinatario)); mod.setCcCt2(n(cuotaDestinatario));
        registrar(caso, "caja_extendida", ValidacionesDeclaracion390.validarCriterioCaja(mod, cab, false, false));
    }

    private static void registrarDevengado(String caso, String... valores) throws Exception {
        DeclaracionModelo cab = cabecera();
        cab.getDeclarante().getDatosEspecificosDeclaracionIVA().setRegimenEspecialSexies(true);
        DeclaracionModelo390 mod = new DeclaracionModelo390();
        for (String valor : valores) {
            String[] par = valor.split("=", 2);
            mod.getClass().getMethod("set" + par[0], BigDecimalBila.class).invoke(mod, n(par[1]));
        }
        List<ErrorValidacion> errores = new ArrayList<ErrorValidacion>(ValidacionesDeclaracion390.validarIvaDevengado(mod, cab, false));
        errores.addAll(ValidacionesDeclaracion390.validarOpsEspecificas(mod, cab, false, false));
        registrar(caso, "devengado_extendido", errores);
    }

    private static void registrarOtros(String caso, String porBiz, String... valores) throws Exception {
        DeclaracionModelo cab = cabecera();
        cab.setPorBiz(n(porBiz));
        DeclaracionModelo390 mod = new DeclaracionModelo390();
        for (String valor : valores) {
            String[] par = valor.split("=", 2);
            mod.getClass().getMethod("set" + par[0], BigDecimalBila.class).invoke(mod, n(par[1]));
        }
        registrar(caso, "otros_extendido", ValidacionesDeclaracion390.validarOtrosDatos(mod, cab, false));
    }

    private static void registrarResultado(String caso, String... valores) throws Exception {
        DeclaracionModelo cab = cabecera();
        DeclaracionModelo390 mod = new DeclaracionModelo390();
        for (String valor : valores) {
            String[] par = valor.split("=", 2);
            if (par[0].equals("GrupoDeEntidades")) {
                cab.getDeclarante().getDatosEspecificosDeclaracionIVA().setGrupoDeEntidades(Boolean.parseBoolean(par[1]));
            } else if (par[0].equals("AutComp")) {
                mod.setAutComp(Boolean.parseBoolean(par[1]));
            } else if (par[0].equals("MrRdmGr")) {
                mod.setMrRdmGr(Boolean.parseBoolean(par[1]));
            } else if (par[0].equals("TipoRes")) {
                mod.setTipoRes(par[1]);
            } else {
                mod.getClass().getMethod("set" + par[0], BigDecimalBila.class).invoke(mod, n(par[1]));
            }
        }
        registrar(caso, "resultado_extendido", ValidacionesDeclaracion390.validarResultado(mod, cab, false, false));
    }

    private static void registrarOperaciones(String caso, String propiedad, String valor) throws Exception {
        DeclaracionModelo cab = cabecera();
        DeclaracionModelo390 mod = new DeclaracionModelo390();
        mod.getClass().getMethod("set" + propiedad, BigDecimalBila.class).invoke(mod, n(valor));
        registrar(caso, "operaciones_extendido", ValidacionesDeclaracion390.validarOpsEspecificas(mod, cab, false, false));
    }

    private static void registrarComunDevengado(String caso, String... valores) throws Exception {
        DeclaracionModelo cab = cabecera();
        DeclaracionModelo390 mod = new DeclaracionModelo390();
        for (String valor : valores) {
            String[] par = valor.split("=", 2);
            cab.getClass().getMethod("set" + par[0], BigDecimalBila.class).invoke(cab, n(par[1]));
        }
        List<ErrorValidacion> errores = new ArrayList<ErrorValidacion>(ValidacionesDeclaracion.validarIvaDevengado(cab, false));
        errores.addAll(ValidacionesDeclaracion390.validarOpsEspecificas(mod, cab, false, false));
        registrar(caso, "comun_devengado_extendido", errores);
    }

    public static void main(String[] args) throws Exception {
        EnsayoFormatosIVA.prepararBases();
        new DeclaracionModeloNegocioImp().crearTablasModeloUsuario();
        new ListaErrores();
        filas.add("caso,grupo,nivel,codigo,propiedad,parametro");

        DeclaracionModelo cab = cabecera();
        DeclaracionModelo390 mod = new DeclaracionModelo390();
        registrar("territorio_valido", "otros", ValidacionesDeclaracion390.validarOtrosDatos(mod, cab, false));

        registrarProrratas("prorratas_general_sin_filas", 91001, true, false);
        registrarProrratas("prorratas_especial_sin_filas", 91002, false, true);
        registrarProrratas("prorratas_general_fila_g", 91003, true, false, "G");
        registrarProrratas("prorratas_general_fila_e", 91004, true, false, "E");
        registrarProrratas("prorratas_especial_fila_g", 91005, false, true, "G");
        registrarProrratas("prorratas_especial_fila_e", 91006, false, true, "E");
        registrarProrratas("prorratas_sin_marca_fila_g", 91007, false, false, "G");
        registrarProrratas("prorratas_ambas_filas", 91008, true, true, "G", "E");
        registrarInfo("info_base_sin_cuota", "IaBcBi4=100.00");
        registrarInfo("info_cuota_sin_base", "IaBcCs4=4.00");
        registrarInfo("info_signo_opuesto", "IaBcBi4=100.00", "IaBcCs4=-4.00");
        registrarInfo("info_deduccion_excede_soportada", "IaBcBi4=100.00", "IaBcCs4=4.00", "IaBcCd4=5.00");
        registrarInfo("info_deduccion_negativa_excede", "IaBcBi4=-100.00", "IaBcCs4=-4.00", "IaBcCd4=-5.00");
        registrarInfo("info_limite_bc", "IaBcBi4=10000000000000.00");
        registrarInfo("info_base_sin_cuota_gs", "IaGsBi10=100.00");
        registrarInfo("info_cuota_sin_base_bi", "IaBiCs21=21.00");
        for (String[] par : new String[][]{
            {"142","143","IaBcBi4","IaBcCs4"}, {"134","135","IaBcBi5","IaBcCs5"}, {"145","146","IaBcBi10","IaBcCs10"}, {"148","149","IaBcBi21","IaBcCs21"},
            {"160","161","IaGsBi4","IaGsCs4"}, {"196","197","IaGsBi5","IaGsCs5"}, {"163","164","IaGsBi10","IaGsCs10"}, {"166","167","IaGsBi21","IaGsCs21"},
            {"175","176","IaBiBi4","IaBiCs4"}, {"227","228","IaBiBi5","IaBiCs5"}, {"178","179","IaBiBi10","IaBiCs10"}, {"181","182","IaBiBi21","IaBiCs21"}
        }) {
            registrarInfo("info_base_" + par[0], par[2] + "=100.00");
            registrarInfo("info_cuota_" + par[1], par[3] + "=4.00");
            registrarInfo("info_signo_" + par[0], par[2] + "=100.00", par[3] + "=-4.00");
        }
        cab = cabecera();
        cab.getDeclarante().getDatosEspecificosDeclaracionIVA().setRegimenEspecialSexies(true);
        mod = new DeclaracionModelo390();
        mod.setOiBi4(n("100.00"));
        mod.setIaBcBi4(n("100.00"));
        mod.setIaBcCs4(n("50.00"));
        registrar("completa_error_previo_bloquea_tipo_info", "declaracion_completa", ValidacionesDeclaracion390.validarDeclaracion390(cab, mod, false, false, "", false));

        cab = cabecera();
        mod = new DeclaracionModelo390();
        mod.setIaBcBi4(n("100.00"));
        mod.setIaBcCs4(n("-4.00"));
        mod.setIaGsBi4(n("100.00"));
        mod.setIaGsCs4(n("50.00"));
        registrar("completa_error_info_bloquea_signos_y_tipos", "declaracion_completa", ValidacionesDeclaracion390.validarDeclaracion390(cab, mod, false, false, "", false));

        cab = cabecera();
        mod = new DeclaracionModelo390();
        mod.setIaBcBi4(n("100.00"));
        mod.setIaGsBi4(n("100.00"));
        mod.setIaGsCs4(n("-4.00"));
        registrar("completa_info_incompleta_bloquea_signos", "declaracion_completa", ValidacionesDeclaracion390.validarDeclaracion390(cab, mod, false, false, "", false));

        registrarCaja("caja_sujeto_base_sin_regimen", false, false, "100.00", "0.00", "0.00", "0.00");
        registrarCaja("caja_sujeto_cuota_sin_regimen", false, false, "0.00", "100.00", "0.00", "0.00");
        registrarCaja("caja_dest_base_sin_marca", false, false, "0.00", "0.00", "100.00", "0.00");
        registrarCaja("caja_dest_cuota_sin_marca", false, false, "0.00", "0.00", "0.00", "100.00");
        registrarCaja("caja_dest_cuota_con_marca", false, true, "0.00", "0.00", "0.00", "100.00");
        registrarCaja("caja_sujeto_limite", false, false, "10000000000000.00", "0.00", "0.00", "0.00");
        registrarCaja("caja_regimen_activo", true, false, "100.00", "100.00", "0.00", "0.00");
        for (String[] par : new String[][]{
            {"26", "27", "OiBi4", "OiCt4"}, {"55", "56", "OiBi5", "OiCt5"}, {"57", "58", "ReBi062", "ReCt062"}, {"28", "29", "OiBi10", "OiCt10"}, {"30", "31", "OiBi21", "OiCt21"}
        }) {
            registrarDevengado("dev_base_" + par[0], par[2] + "=100.00");
            registrarDevengado("dev_cuota_" + par[1], par[3] + "=4.00");
            registrarDevengado("dev_signo_" + par[0], par[2] + "=100.00", par[3] + "=-4.00");
        }
        registrarDevengado("dev_limite_base_26", "OiBi4=10000000000000.00");
        registrarDevengado("dev_limite_cuota_27", "OiCt4=10000000000000.00");
        for (String[] par : new String[][]{
            {"81", "82", "VolOperTc", "PorRes"}, {"83", "84", "VolOperAl", "PorAlav"}, {"85", "86", "VolOperGi", "PorGip"}, {"89", "90", "VolOperNa", "PorNav"}
        }) {
            registrarOtros("otros_volumen_sin_porcentaje_" + par[0], "100.000", par[2] + "=100.00");
            registrarOtros("otros_porcentaje_sin_volumen_" + par[1], "50.000", par[3] + "=50.000");
            registrarOtros("otros_volumen_negativo_" + par[0], "100.000", par[2] + "=-1.00");
            registrarOtros("otros_volumen_limite_" + par[0], "100.000", par[2] + "=10000000000000.00");
        }
        registrarOtros("otros_volumen_biz_limite", "100.000", "VolOperBi=10000000000000.00");
        registrarResultado("resultado_grupo_con_importe", "GrupoDeEntidades=true", "MrRdmGr=true", "Res=1.00");
        registrarResultado("resultado_registro_con_importe", "MrRdmGr=true", "AIng=1.00");
        registrarResultado("resultado_compensar_negativo", "AComp=-1.00");
        registrarResultado("resultado_devuelto_negativo", "ADev=-1.00");
        registrarResultado("resultado_ingresado_negativo", "AIng=-1.00");
        registrarResultado("resultado_previo_ingresado_negativo", "AcIngAnt=-1.00");
        registrarResultado("resultado_previo_devuelto_negativo", "AcDevAnt=-1.00");
        registrarResultado("resultado_deuda_negativa", "TotDt=-1.00");
        registrarResultado("resultado_resultado_limite", "Res=10000000000000.00");
        registrarResultado("resultado_compensar_limite_9", "AComp=1000000000.00");
        registrarResultado("resultado_deuda_limite_9", "TotDt=1000000000.00");
        registrarResultado("resultado_complementaria_deuda_negativa", "AutComp=true", "AIng=100.00", "TotDt=-1.00");
        for (String[] par : new String[][]{
            {"200","OeOpRegGen"}, {"213","OeNoSujVen"}, {"214","OeSujVen"}, {"215","OeIntraGrupo"}, {"216","OeBienesNoHabi"}, {"217","OeBienesInv"}, {"220","OeOtrasConDedu"}, {"223","OeSubvCapi"}
        }) {
            registrarOperaciones("operaciones_negativo_" + par[0], par[1], "-1.00");
            registrarOperaciones("operaciones_limite_" + par[0], par[1], "10000000000000.00");
        }
        for (String[] par : new String[][]{
            {"20","21","RgBi4","RgCt4"}, {"51","52","RgBi5","RgCt5"}, {"22","23","RgBi10","RgCt10"}, {"24","25","RgBi21","RgCt21"},
            {"32","33","ReBi05","ReCt05"}, {"34","35","ReBi14","ReCt14"}, {"36","37","ReBi52","ReCt52"}, {"38","39","ReBi175","ReCt175"}
        }) {
            registrarComunDevengado("comun_base_" + par[0], par[2] + "=100.00");
            registrarComunDevengado("comun_cuota_" + par[1], par[3] + "=4.00");
            registrarComunDevengado("comun_signo_" + par[0], par[2] + "=100.00", par[3] + "=-4.00");
            registrarComunDevengado("comun_limite_base_" + par[0], par[2] + "=10000000000000.00");
            registrarComunDevengado("comun_limite_cuota_" + par[1], par[3] + "=10000000000000.00");
        }

        cab = cabecera(); cab.setPorBiz(n("60.000"));
        mod = new DeclaracionModelo390();
        registrar("territorio_total_60", "otros", ValidacionesDeclaracion390.validarOtrosDatos(mod, cab, false));

        cab = cabecera(); cab.setPorBiz(n("34.567"));
        mod = new DeclaracionModelo390(); mod.setPorAlav(n("65.433"));
        registrar("territorio_tres_decimales", "otros", ValidacionesDeclaracion390.validarOtrosDatos(mod, cab, false));

        cab = cabecera(); cab.setPorBiz(n("50.000"));
        mod = new DeclaracionModelo390(); mod.setPorAlav(n("50.000")); mod.setVolOperBi(n("100.00"));
        registrar("territorio_volumen_incongruente", "otros", ValidacionesDeclaracion390.validarOtrosDatos(mod, cab, false));

        cab = cabecera();
        mod = new DeclaracionModelo390(); mod.setCcBi1(n("100.00")); mod.setCcCt1(n("120.00"));
        registrar("caja_sin_regimen", "caja", ValidacionesDeclaracion390.validarCriterioCaja(mod, cab, false, false));

        cab = cabecera();
        mod = new DeclaracionModelo390(); mod.setCcDest(true);
        registrar("caja_destinatario_vacio", "caja", ValidacionesDeclaracion390.validarCriterioCaja(mod, cab, false, true));

        cab = cabecera();
        mod = new DeclaracionModelo390(); mod.setOeTotal(n("-1.00"));
        registrar("volumen_negativo", "volumen", ValidacionesDeclaracion390.validarOpsEspecificas(mod, cab, false, false));

        cab = cabecera(); cab.setRgCt21(n("21.00")); cab.setRgBi21(n("100.00"));
        mod = new DeclaracionModelo390();
        registrar("volumen_cero_con_iva", "volumen", ValidacionesDeclaracion390.validarOpsEspecificas(mod, cab, false, true));

        cab = cabecera();
        mod = new DeclaracionModelo390(); mod.setPeOpcion(true); mod.setPeRevocacion(true);
        registrar("prorrata_opcion_y_revocacion", "prorrata", ValidacionesDeclaracion390.validarProrrataEspecial(mod, cab, false));

        cab = cabecera();
        mod = new DeclaracionModelo390(); mod.setMrRdmGr(true); mod.setRes(n("5.00"));
        registrar("resultado_registro_mensual", "resultado", ValidacionesDeclaracion390.validarResultado(mod, cab, false, false));

        cab = cabecera();
        mod = new DeclaracionModelo390(); mod.setAutComp(true); mod.setAIng(n("100.00")); mod.setTotDt(n("0.00"));
        registrar("complementaria_deuda_cero", "resultado", ValidacionesDeclaracion390.validarResultado(mod, cab, false, false));

        cab = cabecera();
        mod = new DeclaracionModelo390(); mod.setADev(n("50.00"));
        registrarPrivado("devolucion_sin_cuenta", "resultado", cab, mod, "validarADevolver", new Class<?>[]{DeclaracionModelo390.class, DeclaracionModelo.class}, new Object[]{mod, cab});

        cab = cabecera();
        mod = new DeclaracionModelo390(); mod.setRes(n("-1.00")); mod.setTipoRes("");
        registrar("resultado_negativo_sin_tipo", "resultado", ValidacionesDeclaracion390.validarResultado(mod, cab, false, false));

        cab = cabecera();
        mod = new DeclaracionModelo390(); mod.setRes(n("-1.00")); mod.setTipoRes("C");
        registrar("resultado_compensar_aviso", "resultado", ValidacionesDeclaracion390.validarResultado(mod, cab, false, true));

        cab = cabecera();
        mod = new DeclaracionModelo390(); mod.setADev(n("1000000000.00"));
        registrar("devolucion_limite", "resultado", ValidacionesDeclaracion390.validarResultado(mod, cab, false, false));

        cab = cabecera();
        mod = new DeclaracionModelo390(); mod.setOeOpRegGen(n("-1.00"));
        registrar("volumen_partida_negativa", "volumen", ValidacionesDeclaracion390.validarOpsEspecificas(mod, cab, false, false));

        cab = cabecera();
        mod = new DeclaracionModelo390(); mod.setVolOperTt(n("-1.00"));
        registrar("territorio_volumen_negativo", "otros", ValidacionesDeclaracion390.validarOtrosDatos(mod, cab, false));

        cab = cabecera();
        mod = new DeclaracionModelo390(); mod.setPrGnal(true); mod.setPorProrrEnt(0);
        registrar("prorrata_porcentaje_vacio", "info", ValidacionesDeclaracion390.validarInfoAdicional(mod, cab, false, true));

        cab = cabecera();
        mod = new DeclaracionModelo390(); mod.setPorProrr(35); mod.setPorProrrEnt(35);
        registrarPrivado("prorrata_porcentaje_sin_marca", "info", cab, mod, "validarPorcentajeProrrata", new Class<?>[]{DeclaracionModelo390.class, boolean.class}, new Object[]{mod, false});

        cab = cabecera(); cab.setIdTot(n("30.00"));
        mod = new DeclaracionModelo390();
        registrarPrivado("existencias_omitidas", "info", cab, mod, "validarExistencias", new Class<?>[]{DeclaracionModelo390.class, DeclaracionModelo.class}, new Object[]{mod, cab});

        cab = cabecera(); cab.setIdTot(n("30.00"));
        mod = new DeclaracionModelo390(); mod.setIaTotCd(n("20.00")); mod.setIdOi(n("30.00"));
        registrarPrivado("deduccion_resumen_diferente", "info", cab, mod, "validarTotalCuotaDeducible", new Class<?>[]{DeclaracionModelo390.class, DeclaracionModelo.class, boolean.class}, new Object[]{mod, cab, true});

        cab = cabecera(); cab.setRgCt21(n("210.00")); cab.setRgBi21(n("1000.00"));
        mod = new DeclaracionModelo390(); mod.setOeTotal(n("1.00"));
        registrar("volumen_iva_supera_tolerancia", "volumen", ValidacionesDeclaracion390.validarOpsEspecificas(mod, cab, false, false));

        cab = cabecera(); cab.getDeclarante().getDatosEspecificosDeclaracionIVA().setRegimenEspecialSexies(true);
        mod = new DeclaracionModelo390(); mod.setOiBi4(n("100.00")); mod.setOiCt4(n("50.00"));
        registrar("intragrupo_tipo_incorrecto", "devengado", ValidacionesDeclaracion390.validarIvaDevengado(mod, cab, false));

        cab = cabecera(); cab.getDeclarante().getDatosEspecificosDeclaracionIVA().setRegimenEspecialSexies(true);
        mod = new DeclaracionModelo390(); mod.setOiBi4(n("100.00")); mod.setOiCt4(n("4.99"));
        registrar("intragrupo_tolerancia_un_euro", "devengado", ValidacionesDeclaracion390.validarIvaDevengado(mod, cab, false));

        cab = cabecera();
        mod = new DeclaracionModelo390(); mod.setOiBi4(n("100.00")); mod.setOiCt4(n("4.00"));
        registrar("intragrupo_sin_regimen", "devengado", ValidacionesDeclaracion390.validarIvaDevengado(mod, cab, false));

        cab = cabecera();
        mod = new DeclaracionModelo390(); mod.setIaBcBi4(n("100.00")); mod.setIaBcCs4(n("50.00"));
        registrarPrivado("informacion_tipo_incorrecto", "info", cab, mod, "validarCuotasCalculadas", new Class<?>[]{DeclaracionModelo390.class}, new Object[]{mod});

        cab = cabecera();
        mod = new DeclaracionModelo390(); mod.setIaBcBi4(n("100.00")); mod.setIaBcCs4(n("4.99"));
        registrarPrivado("informacion_tolerancia_un_euro", "info", cab, mod, "validarCuotasCalculadas", new Class<?>[]{DeclaracionModelo390.class}, new Object[]{mod});

        cab = cabecera();
        mod = new DeclaracionModelo390(); mod.setIdOi(n("10000000000000.00"));
        List<ErrorValidacion> limiteDeducible = new ArrayList<ErrorValidacion>(ValidacionesDeclaracion390.validarIvaDeducible(mod, cab, false, false));
        limiteDeducible.addAll(ValidacionesDeclaracion390.validarInfoAdicional(mod, cab, false, false));
        registrar("deducible_importe_limite", "deducible", limiteDeducible);

        cab = cabecera(); cab.getDeclarante().getDatosEspecificosDeclaracionIVA().setRegimenEspecialSexies(true);
        mod = new DeclaracionModelo390(); mod.setOiBi4(n("100.00")); mod.setOiCt4(n("-4.00"));
        registrar("intragrupo_signo", "devengado", ValidacionesDeclaracion390.validarIvaDevengado(mod, cab, false));

        cab = cabecera(); cab.getDeclarante().getDatosEspecificosDeclaracionIVA().setRegimenEspecialSexies(true);
        mod = new DeclaracionModelo390(); mod.setOiBi4(n("100.00"));
        registrar("intragrupo_base_sin_cuota", "devengado", ValidacionesDeclaracion390.validarIvaDevengado(mod, cab, false));

        cab = cabecera(); cab.getDeclarante().getDatosEspecificosDeclaracionIVA().setRegimenEspecialSexies(true);
        mod = new DeclaracionModelo390(); mod.setOiCt4(n("4.00"));
        registrar("intragrupo_cuota_sin_base", "devengado", ValidacionesDeclaracion390.validarIvaDevengado(mod, cab, false));

        cab = cabecera(); cab.getDeclarante().getDatosEspecificosDeclaracionIVA().setRegimenEspecialSexies(true);
        mod = new DeclaracionModelo390(); mod.setOiBi4(n("10000000000000.00"));
        registrar("intragrupo_importe_limite", "devengado", ValidacionesDeclaracion390.validarIvaDevengado(mod, cab, false));

        cab = cabecera();
        mod = new DeclaracionModelo390(); mod.setSinAct(true); mod.setPrGnal(true); mod.setPrEsp(true);
        registrar("inactividad_con_prorratas", "info", ValidacionesDeclaracion390.validarInfoAdicional(mod, cab, false, false));

        cab = cabecera(); cab.setMarcaTr0Bizkaia(true);
        mod = new DeclaracionModelo390();
        registrar("tributacion_cero_porcentaje_informado", "otros", ValidacionesDeclaracion390.validarOtrosDatos(mod, cab, false));

        cab = cabecera();
        mod = new DeclaracionModelo390(); mod.setADev(n("100.00"));
        registrar("presentacion_individual_tipo_dos", "presentacion", ValidacionesDeclaracion390.validarDeclaracion390(cab, mod, false, true, "2", false));
        registrar("presentacion_individual_tipo_uno", "presentacion", ValidacionesDeclaracion390.validarDeclaracion390(cab, mod, false, true, "1", false));
        registrarPrivado("presentacion_colectiva", "presentacion", cab, mod, "validarAdevTotDtPresentacion390", new Class<?>[]{DeclaracionModelo390.class, String.class, boolean.class}, new Object[]{mod, "2", true});

        cab = cabecera();
        mod = new DeclaracionModelo390(); mod.setAutComp(true); mod.setADev(n("100.00"));
        registrar("complementaria_devolucion_sin_previa", "resultado", ValidacionesDeclaracion390.validarResultado(mod, cab, false, false));

        cab = cabecera();
        mod = new DeclaracionModelo390(); mod.setAComp(n("-1.00"));
        registrar("compensacion_negativa", "resultado", ValidacionesDeclaracion390.validarResultado(mod, cab, false, false));

        cab = cabecera();
        mod = new DeclaracionModelo390(); mod.setOiBi5(n("100.00")); mod.setOiCt5(n("5.00"));
        registrar("intragrupo_cinco_no_vigente", "devengado", ValidacionesDeclaracion390.validarImporteNoVigente(mod));

        cab = cabecera(); mod = new DeclaracionModelo390();
        DeclaracionModeloFacturas facturas = new DeclaracionModeloFacturas();
        registrarFacturas("facturas_ausentes", cab, mod, facturas);

        cab = cabecera(); mod = new DeclaracionModelo390(); mod.setSinAct(true);
        facturas = new DeclaracionModeloFacturas();
        registrarFacturas("facturas_ausentes_sin_actividad", cab, mod, facturas);

        cab = cabecera(); mod = new DeclaracionModelo390();
        facturas = new DeclaracionModeloFacturas(); facturas.setEmiSerie01("A"); facturas.setEmiInicio01(1); facturas.setEmiFin01(3); facturas.setEmiSerie02("A"); facturas.setEmiInicio02(1); facturas.setEmiFin02(2);
        registrarFacturas("facturas_serie_duplicada", cab, mod, facturas);

        cab = cabecera(); mod = new DeclaracionModelo390();
        facturas = new DeclaracionModeloFacturas(); facturas.setEmiInicio01(1); facturas.setEmiFin01(2);
        registrarFacturas("facturas_serie_obligatoria", cab, mod, facturas);

        cab = cabecera(); mod = new DeclaracionModelo390();
        facturas = new DeclaracionModeloFacturas(); facturas.setEmiSerie01("A"); facturas.setEmiInicio01(3); facturas.setEmiFin01(2);
        registrarFacturas("facturas_rango_invertido", cab, mod, facturas);

        cab = cabecera(); mod = new DeclaracionModelo390();
        facturas = new DeclaracionModeloFacturas(); facturas.setEmiSerie02("B"); facturas.setEmiInicio02(1); facturas.setEmiFin02(2);
        registrarFacturas("facturas_salto_primera_linea", cab, mod, facturas);

        cab = cabecera(); mod = new DeclaracionModelo390();
        facturas = new DeclaracionModeloFacturas(); facturas.setEmiSerie01("123456789"); facturas.setEmiInicio01(1); facturas.setEmiFin01(2);
        registrarFacturas("facturas_serie_larga", cab, mod, facturas);

        cab = cabecera(); cab.setRgBi21(n("100.00")); cab.setRgCt21(n("21.00")); mod = new DeclaracionModelo390();
        facturas = new DeclaracionModeloFacturas(); facturas.setRecSerie01("R"); facturas.setRecInicio01(1); facturas.setRecFin01(2);
        registrarFacturas("facturas_devengado_sin_emitidas", cab, mod, facturas);

        cab = cabecera(); cab.setIdTot(n("30.00")); mod = new DeclaracionModelo390();
        facturas = new DeclaracionModeloFacturas(); facturas.setEmiSerie01("E"); facturas.setEmiInicio01(1); facturas.setEmiFin01(2);
        registrarFacturas("facturas_deducible_sin_recibidas", cab, mod, facturas);

        cab = cabecera(); mod = new DeclaracionModelo390();
        facturas = new DeclaracionModeloFacturas(); facturas.setMarcaNoExisten(true);
        registrarFacturas("facturas_marca_no_existen", cab, mod, facturas);

        cab = cabecera(); cab.setRgBi4(n("100.00")); cab.setRgCt4(n("50.00"));
        registrar("comun_rg4_tipo_fuera", "comunes", ValidacionesDeclaracion.validarIvaDevengado(cab, false));

        cab = cabecera(); cab.setRgBi4(n("100.00")); cab.setRgCt4(n("4.99"));
        registrar("comun_rg4_tolerancia", "comunes", ValidacionesDeclaracion.validarIvaDevengado(cab, false));

        cab = cabecera(); cab.setRgBi4(n("100.00")); cab.setRgCt4(n("-4.00"));
        registrar("comun_rg4_signo", "comunes", ValidacionesDeclaracion.validarIvaDevengado(cab, false));

        cab = cabecera(); cab.setReBi14(n("100.00")); cab.setReCt14(n("5.00"));
        registrar("comun_recargo_tipo_fuera", "comunes", ValidacionesDeclaracion.validarIvaDevengado(cab, false));

        cab = cabecera(); cab.setAiBi(n("100.00"));
        registrar("comun_adquisicion_no_deducible", "comunes", ValidacionesDeclaracion.validarIvaDeducible(cab, false, false));

        cab = cabecera(); cab.setAiCt(n("21.00")); cab.setIdAi(n("30.00"));
        registrar("comun_deducible_supera_devengado", "comunes", ValidacionesDeclaracion.validarIvaDeducible(cab, false, true));

        cab = cabecera(); cab.getDeclarante().setNif("B12345678"); mod = new DeclaracionModelo390();
        registrar("presentacion_juridica_telematica", "declaracion", ValidacionesDeclaracion390.validarDeclaracion390(cab, mod, false, true, "1", false));

        cab = cabecera(); cab.getDeclarante().setNif("B12345678"); mod = new DeclaracionModelo390();
        registrar("presentacion_juridica_completa", "declaracion_completa", ValidacionesDeclaracion390.validarDeclaracion390(cab, mod, false, true, "1", false));

        cab = cabecera(); cab.getDeclarante().setNif("B12345678"); mod = new DeclaracionModelo390(); mod.setADev(n("100.00"));
        registrar("presentacion_juridica_error_previo", "declaracion_completa", ValidacionesDeclaracion390.validarDeclaracion390(cab, mod, false, true, "1", false));

        cab = cabecera(); cab.getDeclarante().setNif("00000000T"); mod = new DeclaracionModelo390(); mod.setADev(n("100.00"));
        registrar("presentacion_fisica_devolucion", "declaracion_completa", ValidacionesDeclaracion390.validarDeclaracion390(cab, mod, false, true, "1", false));

        cab = cabecera(); cab.getDeclarante().setNif("B12345678"); cab.getDeclarante().getDatosEspecificosDeclaracionIVA().setGranEmpresaIVA(true); mod = new DeclaracionModelo390(); mod.setADev(n("100.00"));
        registrar("presentacion_gran_empresa_devolucion", "declaracion_completa", ValidacionesDeclaracion390.validarDeclaracion390(cab, mod, false, true, "1", false));

        cab = cabecera(); cab.getDeclarante().setNif("B12345678"); cab.getDeclarante().getDatosEspecificosDeclaracionIVA().setGranEmpresaIVA(true); mod = new DeclaracionModelo390();
        registrar("presentacion_gran_empresa", "declaracion", ValidacionesDeclaracion.validarDeclaranteTelematico(cab, new ArrayList<ErrorValidacion>()));

        for (String nombre : new String[]{"perfil_anual_valido", "perfil_simplificada", "perfil_simplificada_juridico_profesional", "perfil_simplificada_alta_posterior", "perfil_sin_actividad", "perfil_sin_datos_iva", "perfil_grupo", "perfil_alta_posterior", "perfil_juridico_profesional", "perfil_k_profesional", "perfil_baja_una_alternativa", "perfil_baja_dos_alternativas", "perfil_concurso_sin_fraccion", "perfil_concurso_previo_valido", "perfil_concurso_previo_erroneo", "perfil_concurso_posterior_erroneo"}) {
            Declarante decl = new Declarante();
            DatosEspecificosDeclaracionIVA datos = new DatosEspecificosDeclaracionIVA();
            datos.setGeneral(!nombre.startsWith("perfil_simplificada"));
            datos.setSimplificada(nombre.startsWith("perfil_simplificada"));
            datos.setVivoEnBizkaia(true);
            datos.setMarcaUsoFamiliaIVA(!nombre.equals("perfil_sin_datos_iva"));
            datos.setGrupoDeEntidades(nombre.equals("perfil_grupo"));
            if (nombre.startsWith("perfil_concurso_")) { datos.setConcursoAcreedores(true); datos.setFechaAuto("15/02/2025"); }
            decl.setDatosEspecificosDeclaracionIVA(datos);
            decl.setNif(nombre.equals("perfil_k_profesional") ? "K12345678" : "B12345678");
            if (!nombre.equals("perfil_sin_actividad")) {
                Actividad actividad = new Actividad();
                actividad.setEjercicio(2025);
                actividad.setEpigrafe(nombre.endsWith("profesional") ? "261410" : "161410");
                actividad.setFechaAlta(nombre.contains("alta_posterior") ? "01/01/2026" : nombre.startsWith("perfil_baja_") ? "01/01/2020" : "");
                actividad.setFechaBaja(nombre.startsWith("perfil_baja_") ? "31/12/2024" : "");
                actividad.setActividadPrincipal(true);
                decl.setActividades(javafx.collections.FXCollections.<Actividad>observableArrayList(actividad));
                if (nombre.startsWith("perfil_baja_")) {
                    int alternativas = nombre.equals("perfil_baja_una_alternativa") ? 1 : 2;
                    for (int j = 0; j < alternativas; j++) {
                        Actividad otra = new Actividad();
                        otra.setEjercicio(2025); otra.setEpigrafe("16141" + j); otra.setFechaAlta("01/01/2025"); otra.setFechaBaja(""); otra.setActividadPrincipal(false);
                        decl.getActividades().add(otra);
                    }
                }
            }
            CabeceraDeclaracion periodo = new CabeceraDeclaracion();
            periodo.setIdModelo("390"); periodo.setIdEjercicio(2025); periodo.setIdPeriodo("0A");
            DeclaracionModelo comun = new DeclaracionModelo(decl, periodo);
            comun.setModelo("390"); comun.setEjercicio(2025); comun.setPeriodo("0A"); comun.setPorBiz(n("100.00")); comun.setFecIni(""); comun.setFecFin("");
            if (nombre.startsWith("perfil_concurso_previo_")) { comun.setFecIni("01/01/2025"); comun.setFecFin(nombre.equals("perfil_concurso_previo_valido") ? "14/02/2025" : "13/02/2025"); comun.setCaPrev(true); }
            if (nombre.equals("perfil_concurso_posterior_erroneo")) { comun.setFecIni("16/02/2025"); comun.setFecFin("31/12/2025"); comun.setCaPost(true); }
            registrar(nombre, "perfil", ValidacionesDeclaracion.validarDeclaracion(comun, periodo, false));
        }

        Files.write(Paths.get(args[0], "validaciones390-java.csv"), String.join("\n", filas).concat("\n").getBytes(StandardCharsets.UTF_8));
    }
}
