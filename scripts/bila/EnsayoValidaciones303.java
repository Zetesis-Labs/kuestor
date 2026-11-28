import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Paths;
import java.lang.reflect.Method;
import java.util.ArrayList;
import java.util.List;
import net.bizkaia.bila.n4li.entidades.CabeceraDeclaracion;
import net.bizkaia.bila.n4li.entidades.Declarante;
import net.bizkaia.bila.n4li.entidades.Actividad;
import net.bizkaia.bila.n4li.gestores.gestorErrores.entidades.ListaErrores;
import net.bizkaia.bila.n4li.entidades.DatosEspecificosDeclaracionIVA;
import net.bizkaia.bila.n4li.utils.BigDecimalBila;
import net.bizkaia.yb25bezd.entidades.DeclaracionModelo;
import net.bizkaia.yb25bezd.entidades.DeclaracionModelo303;
import net.bizkaia.yb25bezd.entidades.ErrorValidacion;
import net.bizkaia.yb25bezd.validaciones.ValidacionesDeclaracion;
import net.bizkaia.yb25bezd.validaciones.ValidacionesDeclaracion303;

public final class EnsayoValidaciones303 {
    private static final class Caso {
        final String nombre;
        final String familia;
        final String entradas;
        final boolean resumen;
        Caso(String nombre, String familia, String entradas, boolean resumen) {
            this.nombre = nombre;
            this.familia = familia;
            this.entradas = entradas;
            this.resumen = resumen;
        }
    }

    private static Caso caso(String nombre, String familia, String entradas) {
        return new Caso(nombre, familia, entradas, false);
    }

    private static Caso resumen(String nombre, String familia, String entradas) {
        return new Caso(nombre, familia, entradas, true);
    }

    private static String csv(String valor) {
        return "\"" + valor.replace("\"", "\"\"") + "\"";
    }

    private static void ponerImporte(Object destino, String propiedad, String valor) throws Exception {
        String nombre = "set" + Character.toUpperCase(propiedad.charAt(0)) + propiedad.substring(1);
        Method setter = destino.getClass().getMethod(nombre, BigDecimalBila.class);
        setter.invoke(destino, new BigDecimalBila(valor));
    }

    private static void preparar(Caso caso, DeclaracionModelo cab, CabeceraDeclaracion cabecera, DeclaracionModelo303 mod, DatosEspecificosDeclaracionIVA datos) throws Exception {
        for (String entrada : caso.entradas.split(";")) {
            String[] par = entrada.split("=", 2);
            if (par.length != 2) throw new IllegalArgumentException(entrada);
            String clave = par[0], valor = par[1];
            if (clave.equals("periodo")) { cab.setPeriodo(valor); cabecera.setIdPeriodo(valor); continue; }
            if (clave.equals("nif")) { cab.getDeclarante().setNif(valor); continue; }
            if (clave.equals("granEmpresa")) { datos.setGranEmpresaIVA(Boolean.parseBoolean(valor)); continue; }
            if (clave.equals("general")) { datos.setGeneral(Boolean.parseBoolean(valor)); continue; }
            if (clave.equals("simplificada")) { datos.setSimplificada(Boolean.parseBoolean(valor)); continue; }
            if (clave.equals("vivoEnBizkaia")) { datos.setVivoEnBizkaia(Boolean.parseBoolean(valor)); continue; }
            if (clave.equals("grupo")) { datos.setGrupoDeEntidades(Boolean.parseBoolean(valor)); continue; }
            if (clave.equals("marcaUsoFamilia")) { datos.setMarcaUsoFamiliaIVA(Boolean.parseBoolean(valor)); continue; }
            if (clave.equals("concurso")) { datos.setConcursoAcreedores(Boolean.parseBoolean(valor)); continue; }
            if (clave.equals("fechaAuto")) { datos.setFechaAuto(valor); continue; }
            if (clave.equals("fecIni")) { cab.setFecIni(valor); continue; }
            if (clave.equals("fecFin")) { cab.setFecFin(valor); continue; }
            if (clave.equals("caPrev")) { cab.setCaPrev(Boolean.parseBoolean(valor)); continue; }
            if (clave.equals("caPost")) { cab.setCaPost(Boolean.parseBoolean(valor)); continue; }
            if (clave.equals("actividadPrincipal")) { cab.getDeclarante().getActividades().get(0).setActividadPrincipal(Boolean.parseBoolean(valor)); continue; }
            if (clave.equals("actividadEjercicio")) { cab.getDeclarante().getActividades().get(0).setEjercicio(Integer.parseInt(valor)); continue; }
            if (clave.equals("actividadEpigrafe")) { cab.getDeclarante().getActividades().get(0).setEpigrafe(valor); continue; }
            if (clave.equals("actividadAlta")) { cab.getDeclarante().getActividades().get(0).setFechaAlta(valor); continue; }
            if (clave.equals("actividadBaja")) { cab.getDeclarante().getActividades().get(0).setFechaBaja(valor); continue; }
            if (clave.equals("alternativas")) {
                int cantidad = Integer.parseInt(valor);
                for (int i = 0; i < cantidad; i++) {
                    Actividad otra = new Actividad();
                    otra.setEjercicio(2026); otra.setEpigrafe("1");
                    otra.setFechaAlta("01/01/2026"); otra.setFechaBaja("");
                    cab.getDeclarante().getActividades().add(otra);
                }
                continue;
            }
            if (clave.equals("marcaTr0Bizkaia")) { cab.setMarcaTr0Bizkaia(Boolean.parseBoolean(valor)); continue; }
            if (clave.equals("rdm")) { datos.setRegistroDevolucionMensual(Boolean.parseBoolean(valor)); continue; }
            if (clave.equals("criterioCaja")) { datos.setRegimenEspecialCriterioCaja(Boolean.parseBoolean(valor)); continue; }
            if (clave.equals("hidrocarburos")) { datos.setHidrocarburos(Boolean.parseBoolean(valor)); continue; }
            if (clave.equals("peOpcion")) { mod.setPeOpcion(Boolean.parseBoolean(valor)); continue; }
            if (clave.equals("peRevocacion")) { mod.setPeRevocacion(Boolean.parseBoolean(valor)); continue; }
            if (clave.equals("prGnal")) { mod.setPrGnal(Boolean.parseBoolean(valor)); continue; }
            if (clave.equals("prEsp")) { mod.setPrEsp(Boolean.parseBoolean(valor)); continue; }
            if (clave.equals("ccDest")) { mod.setCcDest(Boolean.parseBoolean(valor)); continue; }
            if (clave.equals("autComp")) { mod.setAutComp(Boolean.parseBoolean(valor)); continue; }
            if (clave.equals("aDevolver")) { mod.setADevolver(Boolean.parseBoolean(valor)); continue; }
            if (clave.equals("tipoRes")) { mod.setTipoRes(valor); continue; }
            if (clave.equals("porProrr")) { mod.setPorProrr(Integer.parseInt(valor)); continue; }
            if (clave.equals("porProrrEnt")) { mod.setPorProrrEnt(Integer.parseInt(valor)); continue; }
            if (clave.startsWith("cab.")) { ponerImporte(cab, clave.substring(4), valor); continue; }
            ponerImporte(mod, clave, valor);
        }
    }

    private static List<ErrorValidacion> validar(Caso caso, DeclaracionModelo cab, CabeceraDeclaracion cabecera, DeclaracionModelo303 mod) {
        switch (caso.familia) {
        case "deducible": return ValidacionesDeclaracion303.validarIvaDeducible(mod, false);
        case "otros": return ValidacionesDeclaracion303.validarOtrosDatos(mod, cab, false);
        case "operaciones": return ValidacionesDeclaracion303.validarOpsEspecificas(mod, false);
        case "prorrata": return ValidacionesDeclaracion303.validarProrrataEspecial(mod, cab, false, caso.resumen);
        case "caja": return ValidacionesDeclaracion303.validarCriterioCaja(mod, cab, false, caso.resumen);
        case "informacion": return ValidacionesDeclaracion303.validarInfoAdicional(mod, cab, false, caso.resumen);
        case "resultado": return ValidacionesDeclaracion303.validarResultado(mod, cab, false, caso.resumen);
        case "comunDevengo": return ValidacionesDeclaracion.validarIvaDevengado(cab, false);
        case "comunDeducible": return ValidacionesDeclaracion.validarIvaDeducible(cab, false, caso.resumen);
        case "comunOtros": return ValidacionesDeclaracion.validarOtrosDatos(cab, false);
        case "declaracion": return ValidacionesDeclaracion303.validarDeclaracion303(cab, mod, caso.resumen, false, "");
        case "declaracionTelematica": return ValidacionesDeclaracion303.validarDeclaracion303(cab, mod, caso.resumen, true, "1");
        case "declaracionTelematicaComunDevengo": {
            List<ErrorValidacion> errores = new ArrayList<ErrorValidacion>(ValidacionesDeclaracion303.validarDeclaracion303(cab, mod, caso.resumen, true, "1"));
            errores.addAll(ValidacionesDeclaracion.validarIvaDevengado(cab, false));
            return errores;
        }
        case "declaracionTelematicaComunes": {
            List<ErrorValidacion> errores = new ArrayList<ErrorValidacion>(ValidacionesDeclaracion303.validarDeclaracion303(cab, mod, caso.resumen, true, "1"));
            errores.addAll(ValidacionesDeclaracion.validarIvaDevengado(cab, false));
            errores.addAll(ValidacionesDeclaracion.validarIvaDeducible(cab, false, caso.resumen));
            errores.addAll(ValidacionesDeclaracion.validarOtrosDatos(cab, false));
            return errores;
        }
        case "perfil": return ValidacionesDeclaracion.validarDeclaracion(cab, cabecera, caso.resumen);
        default: throw new IllegalArgumentException(caso.familia);
        }
    }

    public static void main(String[] args) throws Exception {
        EnsayoFormatosIVA.prepararBases();
        new ListaErrores();
        List<Caso> casos = new ArrayList<Caso>();
        casos.add(caso("prorrataDoble", "prorrata", "peOpcion=true;peRevocacion=true;rdm=true;periodo=12M"));
        casos.add(caso("prorrataSinRDM", "prorrata", "peOpcion=true;rdm=false;periodo=12M"));
        casos.add(caso("prorrataDiciembre", "prorrata", "peOpcion=true;rdm=true;periodo=1T"));
        casos.add(resumen("prorrataDiciembreResumen", "prorrata", "peOpcion=true;rdm=true;periodo=1T"));
        casos.add(caso("prorrataDiciembreValido", "prorrata", "peOpcion=true;rdm=true;periodo=12M"));
        casos.add(caso("cajaSujetoSinRegimen", "caja", "criterioCaja=false;ccBi1=100.00"));
        casos.add(caso("cajaDestinatarioSinMarca", "caja", "criterioCaja=false;ccBi2=100.00"));
        casos.add(caso("cajaDestinatarioMarcadoVacio", "caja", "ccDest=true"));
        casos.add(caso("cajaSujetoCuotaMayor", "caja", "criterioCaja=true;ccBi1=100.00;ccCt1=101.00"));
        casos.add(resumen("cajaSujetoCuotaMayorResumen", "caja", "criterioCaja=true;ccBi1=100.00;ccCt1=101.00"));
        casos.add(caso("cajaDestinatarioCuotaMayor", "caja", "ccDest=true;ccBi2=100.00;ccCt2=101.00"));
        casos.add(caso("cajaValida", "caja", "criterioCaja=true;ccDest=true;ccBi1=100.00;ccCt1=21.00;ccBi2=100.00;ccCt2=21.00"));
        casos.add(caso("resultadoNegativoImporte", "resultado", "compensar=-1.00"));
        casos.add(caso("resultadoComplementariaIngreso", "resultado", "autComp=true;total=-1.00;ingresar=1.00"));
        casos.add(caso("resultadoComplementariaDevolucion", "resultado", "autComp=true;total=-1.00;devolver=1.00"));
        casos.add(caso("resultadoDevolucionSinRDM", "resultado", "devolver=1.00;rdm=false"));
        casos.add(caso("resultadoCompensarRDM", "resultado", "resultado=-1.00;compensar=1.00;tipoRes=C;rdm=true"));
        casos.add(caso("resultadoCompensarValido", "resultado", "resultado=-1.00;compensar=1.00;tipoRes=C;rdm=false"));
        casos.add(caso("resultadoTotalFuera", "resultado", "total=1000000000.00"));
        casos.add(caso("resultadoLimiteGeneral", "resultado", "resultado=10000000000000.00"));
        casos.add(caso("deducibleFuera", "deducible", "idRegulPro=10000000000000.00"));
        casos.add(caso("operacionesFuera", "operaciones", "expor=-10000000000000.00"));
        casos.add(caso("operacionesLimite", "operaciones", "expor=9999999999999.99"));
        casos.add(caso("operacionesSegundaFuera", "operaciones", "entInt=10000000000000.00"));
        casos.add(caso("hidrocarburosSinRegimen", "otros", "pagoHidrocarburos=1.00;hidrocarburos=false"));
        casos.add(caso("hidrocarburosConRegimen", "otros", "pagoHidrocarburos=1.00;hidrocarburos=true"));
        casos.add(caso("informacionBaseVacia", "informacion", "iaBcCs4=4.00"));
        casos.add(caso("informacionCuotaVacia", "informacion", "iaBcBi4=100.00"));
        casos.add(caso("informacionDeducibleMayor", "informacion", "iaBcBi4=100.00;iaBcCs4=4.00;iaBcCd4=5.00"));
        casos.add(caso("informacionTipoFuera", "informacion", "iaBcBi4=100.00;iaBcCs4=10.00"));
        casos.add(caso("informacionTipoToleranciaDentro", "informacion", "iaBcBi4=100.00;iaBcCs4=4.10"));
        casos.add(caso("informacionTipoToleranciaFuera", "informacion", "iaBcBi4=100.00;iaBcCs4=4.11"));
        casos.add(caso("informacionLimite", "informacion", "iaBcBi4=10000000000000.00"));
        casos.add(caso("informacionSignoCuota", "informacion", "iaBcBi4=-100.00;iaBcCs4=4.00"));
        casos.add(caso("informacionPresenciaBloqueaTipo", "informacion", "iaBcBi4=100.00;iaBcBi10=100.00;iaBcCs10=20.00"));
        casos.add(caso("informacionPresenciaBloqueaSigno", "informacion", "iaBcBi4=100.00;iaBcBi10=-100.00;iaBcCs10=10.00"));
        casos.add(caso("informacionCuotaDeducibleNegativa", "informacion", "iaBcBi4=-100.00;iaBcCs4=-4.00;iaBcCd4=-5.00"));
        casos.add(caso("informacionProrrataSinMarca", "informacion", "porProrr=37;porProrrEnt=37"));
        casos.add(caso("informacionProrrataMarcadaVacia", "informacion", "prGnal=true"));
        casos.add(caso("informacionProrrataFuera", "informacion", "prGnal=true;porProrr=101;porProrrEnt=101"));
        casos.add(caso("informacionSumaDeduccion", "informacion", "cab.idOi=30.00;iaTotCd=20.00"));
        casos.add(caso("informacionSumaDeduccionValida", "informacion", "cab.idOi=30.00;iaTotCd=30.00"));
        casos.add(caso("comunDevengoBaseVacia", "comunDevengo", "cab.rgCt4=4.00"));
        casos.add(caso("comunDevengoCuotaVacia", "comunDevengo", "cab.rgBi4=100.00"));
        casos.add(caso("comunDevengoTipoFuera", "comunDevengo", "cab.rgBi4=100.00;cab.rgCt4=10.00"));
        casos.add(caso("comunDevengoToleranciaDentro", "comunDevengo", "cab.rgBi4=100.00;cab.rgCt4=4.10"));
        casos.add(caso("comunDevengoToleranciaFuera", "comunDevengo", "cab.rgBi4=100.00;cab.rgCt4=4.11"));
        casos.add(caso("comunDevengoSignoCuota", "comunDevengo", "cab.rgBi4=-100.00;cab.rgCt4=4.00"));
        casos.add(caso("comunDevengoLimite", "comunDevengo", "cab.rgBi4=10000000000000.00"));
        casos.add(caso("comunDevengoNoVigente5", "comunDevengo", "cab.rgBi5=100.00;cab.rgCt5=5.00"));
        casos.add(caso("comunDeducibleSinDevengo", "comunDeducible", "cab.aiBi=100.00"));
        casos.add(caso("comunDeducibleMayor", "comunDeducible", "cab.aiCt=4.00;cab.idAi=5.00"));
        casos.add(caso("comunDeducibleLimite", "comunDeducible", "cab.idOi=10000000000000.00"));
        casos.add(caso("comunOtrosPorBizVacio", "comunOtros", "cab.porBiz=0.00"));
        casos.add(caso("comunOtrosPorBizInformado", "comunOtros", "cab.porBiz=50.00;marcaTr0Bizkaia=true"));
        casos.add(caso("comunOtrosPorBizDecimales", "comunOtros", "cab.porBiz=34.567"));
        casos.add(caso("comunOtrosPorBizFuera", "comunOtros", "cab.porBiz=100.01"));
        casos.add(caso("comunOtrosCompensacionNegativa", "comunOtros", "cab.cuotaComp=-1.00"));
        casos.add(caso("comunOtrosLimite", "comunOtros", "cab.idDif=10000000000000.00"));
        casos.add(caso("perfilGeneralValido", "perfil", "periodo=1T"));
        casos.add(caso("perfilGeneralCuartoTrimestre", "perfil", "periodo=4T"));
        casos.add(caso("perfilGeneralDiciembreSinRDM", "perfil", "periodo=12M"));
        casos.add(caso("perfilGeneralDiciembreConRDM", "perfil", "periodo=12M;rdm=true"));
        casos.add(caso("perfilGeneralMesSinRegimen", "perfil", "periodo=1M"));
        casos.add(caso("perfilGranEmpresaTrimestre", "perfil", "periodo=1T;granEmpresa=true"));
        casos.add(caso("perfilGranEmpresaMes", "perfil", "periodo=1M;granEmpresa=true"));
        casos.add(caso("perfilRDMTrimestre", "perfil", "periodo=1T;rdm=true"));
        casos.add(caso("perfilHidrocarburosTrimestre", "perfil", "periodo=1T;hidrocarburos=true"));
        casos.add(caso("perfilSinActividadPrincipal", "perfil", "actividadPrincipal=false"));
        casos.add(caso("perfilActividadOtroEjercicio", "perfil", "actividadEjercicio=2025"));
        casos.add(caso("perfilActividadJuridicoSeccion2", "perfil", "nif=B12345678;actividadEpigrafe=2"));
        for (char letra : "ABCDEFGHJKLMNPQRSUVWXYZ".toCharArray()) {
            casos.add(caso("perfilActividadSeccion2NIF_" + letra, "perfil", "nif=" + letra + "12345678;actividadEpigrafe=2"));
        }
        casos.add(caso("perfilActividadAltaPosterior", "perfil", "actividadAlta=01/01/2027"));
        casos.add(caso("perfilSinDatosIVA", "perfil", "marcaUsoFamilia=false"));
        casos.add(caso("perfilSimplificada303", "perfil", "general=false;simplificada=true;vivoEnBizkaia=true"));
        casos.add(caso("perfilSimplificadaFueraBizkaia", "perfil", "general=false;simplificada=true;vivoEnBizkaia=false"));
        casos.add(caso("perfilGrupo303", "perfil", "general=false;grupo=true"));
        casos.add(caso("perfilPrincipalBajaSinAlternativa", "perfil", "actividadAlta=01/01/2020;actividadBaja=31/12/2025"));
        casos.add(caso("perfilPrincipalBajaUnaAlternativa", "perfil", "actividadAlta=01/01/2020;actividadBaja=31/12/2025;alternativas=1"));
        casos.add(caso("perfilPrincipalBajaDosAlternativas", "perfil", "actividadAlta=01/01/2020;actividadBaja=31/12/2025;alternativas=2"));
        casos.add(caso("perfilConcursoSinFraccion", "perfil", "concurso=true;fechaAuto=15/02/2026"));
        casos.add(caso("perfilConcursoPrevioValido", "perfil", "concurso=true;fechaAuto=15/02/2026;fecIni=01/01/2026;fecFin=14/02/2026;caPrev=true"));
        casos.add(caso("perfilConcursoPrevioFechaErronea", "perfil", "concurso=true;fechaAuto=15/02/2026;fecIni=01/01/2026;fecFin=13/02/2026;caPrev=true"));
        casos.add(caso("perfilConcursoPosteriorValido", "perfil", "concurso=true;fechaAuto=15/02/2026;fecIni=15/02/2026;fecFin=31/03/2026;caPost=true"));
        casos.add(caso("perfilConcursoPosteriorFechaErronea", "perfil", "concurso=true;fechaAuto=15/02/2026;fecIni=16/02/2026;fecFin=31/03/2026;caPost=true"));
        casos.add(caso("perfilConcursoAutoFueraConFechas", "perfil", "concurso=true;fechaAuto=15/04/2026;fecIni=01/01/2026;fecFin=31/03/2026"));
        casos.add(caso("perfilConcursoMesAntesAuto", "perfil", "concurso=true;fechaAuto=15/02/2026;periodo=1M"));
        casos.add(caso("perfilConcursoTrimestreDespuesAuto", "perfil", "concurso=true;fechaAuto=15/02/2026;periodo=2T"));
        casos.add(caso("declaracionDevolverSinCuenta", "declaracion", "devolver=10.00;rdm=true"));
        casos.add(caso("declaracionDevolverConDeuda", "declaracion", "devolver=10.00;totDeuda=1.00;rdm=true"));
        casos.add(caso("declaracionErrorPrevioBloqueaTipo", "declaracion", "idRegulPro=10000000000000.00;iaBcBi4=100.00;iaBcCs4=10.00"));
        casos.add(caso("telematicaNIFJuridico", "declaracionTelematica", "nif=B12345678"));
        casos.add(caso("telematicaRDM", "declaracionTelematica", "nif=B12345678;rdm=true"));
        casos.add(caso("telematicaGranEmpresa", "declaracionTelematica", "nif=B12345678;granEmpresa=true"));
        casos.add(caso("telematicaErrorDuplicado", "declaracionTelematica", "nif=B12345678;idRegulPro=10000000000000.00"));
        casos.add(caso("telematicaModeloDuplicadoComunUnico", "declaracionTelematicaComunDevengo", "nif=B12345678;idRegulPro=10000000000000.00;cab.rgBi4=10000000000000.00"));
        casos.add(caso("telematicaTresFamiliasComunes", "declaracionTelematicaComunes", "nif=B12345678;idRegulPro=10000000000000.00;cab.rgBi4=10000000000000.00;cab.aiBi=10000000000000.00;cab.idOi=10000000000000.00;cab.cuotaComp=10000000000000.00"));
        for (char letra : "ABCDFGPQSUNWRXYZ".toCharArray()) {
            casos.add(caso("telematicaNIF_" + letra, "declaracionTelematica", "nif=" + letra + "12345678"));
        }
        String[][] tasasInfo = {
            {"iaBcBi4", "iaBcCs4", "10.00"}, {"iaBcBi5", "iaBcCs5", "10.00"},
            {"iaBcBi10", "iaBcCs10", "20.00"}, {"iaBcBi21", "iaBcCs21", "30.00"},
            {"iaGsBi4", "iaGsCs4", "10.00"}, {"iaGsBi5", "iaGsCs5", "10.00"},
            {"iaGsBi10", "iaGsCs10", "20.00"}, {"iaGsBi21", "iaGsCs21", "30.00"},
            {"iaBiBi4", "iaBiCs4", "10.00"}, {"iaBiBi10", "iaBiCs10", "20.00"},
            {"iaBiBi21", "iaBiCs21", "30.00"}
        };
        for (String[] tasa : tasasInfo) {
            casos.add(caso("infoBaseSinCuota_" + tasa[0], "informacion", tasa[0] + "=100.00"));
            casos.add(caso("infoCuotaSinBase_" + tasa[1], "informacion", tasa[1] + "=4.00"));
            casos.add(caso("infoTipoFuera_" + tasa[1], "informacion", tasa[0] + "=100.00;" + tasa[1] + "=" + tasa[2]));
            casos.add(caso("infoSigno_" + tasa[1], "informacion", tasa[0] + "=-100.00;" + tasa[1] + "=4.00"));
        }
        String[][] deducciones = {
            {"iaBcBi4", "iaBcCs4", "iaBcCd4", "4.00"},
            {"iaBcBi5", "iaBcCs5", "iaBcCd5", "5.00"},
            {"iaBcBi10", "iaBcCs10", "iaBcCd10", "10.00"},
            {"iaBcBi21", "iaBcCs21", "iaBcCd21", "21.00"},
            {"iaBcBi45", "iaBcCs45", "iaBcCd45", "4.00"},
            {"iaBcBi", "iaBcCs", "iaBcCd", "4.00"},
            {"iaGsBi4", "iaGsCs4", "iaGsCd4", "4.00"},
            {"iaGsBi5", "iaGsCs5", "iaGsCd5", "5.00"},
            {"iaGsBi10", "iaGsCs10", "iaGsCd10", "10.00"},
            {"iaGsBi21", "iaGsCs21", "iaGsCd21", "21.00"},
            {"iaGsBi", "iaGsCs", "iaGsCd", "4.00"},
            {"iaBiBi4", "iaBiCs4", "iaBiCd4", "4.00"},
            {"iaBiBi10", "iaBiCs10", "iaBiCd10", "10.00"},
            {"iaBiBi21", "iaBiCs21", "iaBiCd21", "21.00"},
            {"iaBiBi", "iaBiCs", "iaBiCd", "4.00"}
        };
        for (String[] par : deducciones) {
            casos.add(caso("deducibleMayor_" + par[2], "informacion", par[0] + "=100.00;" + par[1] + "=" + par[3] + ";" + par[2] + "=30.00"));
            casos.add(caso("deducibleNegativa_" + par[2], "informacion", par[0] + "=-100.00;" + par[1] + "=-" + par[3] + ";" + par[2] + "=-30.00"));
        }
        String[][] tasasDevengo = {
            {"rgBi4", "rgCt4", "10.00"}, {"rgBi5", "rgCt5", "10.00"},
            {"rgBi10", "rgCt10", "20.00"}, {"rgBi21", "rgCt21", "30.00"},
            {"reBi05", "reCt05", "10.00"}, {"reBi14", "reCt14", "10.00"},
            {"reBi52", "reCt52", "10.00"}, {"reBi175", "reCt175", "10.00"}
        };
        for (String[] tasa : tasasDevengo) {
            casos.add(caso("devengoBaseSinCuota_" + tasa[0], "comunDevengo", "cab." + tasa[0] + "=100.00"));
            casos.add(caso("devengoCuotaSinBase_" + tasa[1], "comunDevengo", "cab." + tasa[1] + "=4.00"));
            casos.add(caso("devengoTipoFuera_" + tasa[1], "comunDevengo", "cab." + tasa[0] + "=100.00;cab." + tasa[1] + "=" + tasa[2]));
            casos.add(caso("devengoSigno_" + tasa[1], "comunDevengo", "cab." + tasa[0] + "=-100.00;cab." + tasa[1] + "=4.00"));
        }
        casos.add(caso("perfilSimplificadaActividadNIFIncompatible", "perfil", "general=false;simplificada=true;nif=B12345678;actividadEpigrafe=2"));
        casos.add(caso("perfilSimplificadaAltaPosterior", "perfil", "general=false;simplificada=true;actividadAlta=01/01/2027"));
        casos.add(caso("perfilSimplificadaBajaDosAlternativas", "perfil", "general=false;simplificada=true;actividadAlta=01/01/2020;actividadBaja=31/12/2025;alternativas=2"));
        String[][] limites = {
            {"informacion", "iaBcBi4"},
            {"informacion", "iaBcBi5"},
            {"informacion", "iaBcBi10"},
            {"informacion", "iaBcBi21"},
            {"informacion", "iaBcBi45"},
            {"informacion", "iaBcBi"},
            {"informacion", "iaBcBiTot"},
            {"informacion", "iaGsBi4"},
            {"informacion", "iaGsBi5"},
            {"informacion", "iaGsBi10"},
            {"informacion", "iaGsBi21"},
            {"informacion", "iaGsBi"},
            {"informacion", "iaGsBiTot"},
            {"informacion", "iaBiBi4"},
            {"informacion", "iaBiBi10"},
            {"informacion", "iaBiBi21"},
            {"informacion", "iaBiBi"},
            {"informacion", "iaBiBiTot"},
            {"informacion", "iaBcCs4"},
            {"informacion", "iaBcCs5"},
            {"informacion", "iaBcCs10"},
            {"informacion", "iaBcCs21"},
            {"informacion", "iaBcCs45"},
            {"informacion", "iaBcCs"},
            {"informacion", "iaBcCsTot"},
            {"informacion", "iaGsCs4"},
            {"informacion", "iaGsCs5"},
            {"informacion", "iaGsCs10"},
            {"informacion", "iaGsCs21"},
            {"informacion", "iaGsCs"},
            {"informacion", "iaGsCsTot"},
            {"informacion", "iaBiCs4"},
            {"informacion", "iaBiCs10"},
            {"informacion", "iaBiCs21"},
            {"informacion", "iaBiCs"},
            {"informacion", "iaBiCsTot"},
            {"informacion", "iaBcCd4"},
            {"informacion", "iaBcCd5"},
            {"informacion", "iaBcCd10"},
            {"informacion", "iaBcCd21"},
            {"informacion", "iaBcCd45"},
            {"informacion", "iaBcCd"},
            {"informacion", "iaBcCdTot"},
            {"informacion", "iaGsCd4"},
            {"informacion", "iaGsCd5"},
            {"informacion", "iaGsCd10"},
            {"informacion", "iaGsCd21"},
            {"informacion", "iaGsCd"},
            {"informacion", "iaGsCdTot"},
            {"informacion", "iaBiCd4"},
            {"informacion", "iaBiCd10"},
            {"informacion", "iaBiCd21"},
            {"informacion", "iaBiCd"},
            {"informacion", "iaBiCdTot"},
            {"informacion", "iaTotBi"},
            {"informacion", "iaTotCs"},
            {"informacion", "iaTotCd"},
            {"comunDevengo", "cab.rgBi4"},
            {"comunDevengo", "cab.rgBi5"},
            {"comunDevengo", "cab.rgBi10"},
            {"comunDevengo", "cab.rgBi21"},
            {"comunDevengo", "cab.reBi05"},
            {"comunDevengo", "cab.reBi14"},
            {"comunDevengo", "cab.reBi52"},
            {"comunDevengo", "cab.reBi175"},
            {"comunDevengo", "cab.aiBi"},
            {"comunDevengo", "cab.ispBi"},
            {"comunDevengo", "cab.mbcBi"},
            {"comunDevengo", "cab.mbc2Bi"},
            {"comunDevengo", "cab.rgCt4"},
            {"comunDevengo", "cab.rgCt5"},
            {"comunDevengo", "cab.rgCt10"},
            {"comunDevengo", "cab.rgCt21"},
            {"comunDevengo", "cab.reCt05"},
            {"comunDevengo", "cab.reCt14"},
            {"comunDevengo", "cab.reCt52"},
            {"comunDevengo", "cab.reCt175"},
            {"comunDevengo", "cab.aiCt"},
            {"comunDevengo", "cab.ispCt"},
            {"comunDevengo", "cab.mbcCt"},
            {"comunDevengo", "cab.mbc2Ct"},
            {"comunDevengo", "cab.totCt"},
            {"caja", "ccBi1"},
            {"caja", "ccCt1"},
            {"caja", "ccBi2"},
            {"caja", "ccCt2"},
            {"operaciones", "expor"},
            {"operaciones", "entInt"},
            {"operaciones", "otrOper"},
            {"operaciones", "operInv"},
            {"operaciones", "operPres"},
            {"operaciones", "operOss"},
            {"declaracion", "rsdoRegul"},
            {"declaracion", "resultado"},
            {"declaracion", "compensar"},
            {"declaracion", "devolver"},
            {"declaracion", "ingresar"},
            {"declaracion", "acIngAnt"},
            {"declaracion", "acDevAnt"},
            {"declaracion", "total"}
        };
        String[] bordes = {"9999999999999.99", "10000000000000.00", "-10000000000000.00"};
        for (String[] limite : limites) {
            for (int i = 0; i < bordes.length; i++) {
                casos.add(caso("limites_" + limite[1] + "_" + i, limite[0], limite[1] + "=" + bordes[i]));
            }
        }
        for (String propiedad : new String[]{"compensar", "devolver", "total"}) {
            String[] resultados = {"999999999.99", "1000000000.00", "-999999999.99", "-1000000000.00"};
            for (int i = 0; i < resultados.length; i++) {
                casos.add(caso("limites_resultado_" + propiedad + "_" + i, "declaracion", propiedad + "=" + resultados[i]));
            }
        }
        casos.add(caso("cajaNegativaMarcada", "caja", "criterioCaja=true;ccDest=true;ccBi1=-100.00;ccCt1=-21.00;ccBi2=-100.00;ccCt2=-21.00"));
        casos.add(caso("cajaNegativaSinMarca", "caja", "ccBi1=-100.00;ccCt1=-21.00;ccBi2=-100.00;ccCt2=-21.00"));
        List<String> filas = new ArrayList<String>();
        filas.add("caso,familia,entradas,codigo,prefijo,campo,propiedad,parametro");
        for (Caso caso : casos) {
            DatosEspecificosDeclaracionIVA datos = new DatosEspecificosDeclaracionIVA();
            Declarante declarante = new Declarante();
            declarante.setDatosEspecificosDeclaracionIVA(datos);
            datos.setGeneral(true);
            datos.setMarcaUsoFamiliaIVA(true);
            datos.setVivoEnBizkaia(true);
            declarante.setNif("00000000T");
            Actividad actividad = new Actividad();
            actividad.setEjercicio(2026);
            actividad.setEpigrafe("1");
            actividad.setFechaAlta("");
            actividad.setFechaBaja("");
            actividad.setActividadPrincipal(true);
            declarante.setActividades(javafx.collections.FXCollections.<Actividad>observableArrayList(actividad));
            CabeceraDeclaracion cabecera = new CabeceraDeclaracion();
            cabecera.setIdModelo("303"); cabecera.setIdEjercicio(2026); cabecera.setIdPeriodo("1T");
            DeclaracionModelo cab = new DeclaracionModelo(declarante, cabecera);
            cab.setModelo("303");
            cab.setEjercicio(2026);
            cab.setPeriodo("1T");
            cab.setFecIni(""); cab.setFecFin("");
            cab.setPorBiz(new BigDecimalBila("100.00"));
            DeclaracionModelo303 mod = new DeclaracionModelo303();
            mod.setTipoRes("");
            preparar(caso, cab, cabecera, mod, datos);
            List<ErrorValidacion> errores = validar(caso, cab, cabecera, mod);
            if (caso.nombre.startsWith("limites_")) {
                List<ErrorValidacion> limitesEncontrados = new ArrayList<ErrorValidacion>();
                for (ErrorValidacion error : errores) {
                    if (error.getError().startsWith("error.importe.limite")) limitesEncontrados.add(error);
                }
                errores = limitesEncontrados;
            }
            if (errores.isEmpty()) {
                filas.add(csv(caso.nombre) + "," + csv(caso.familia) + "," + csv(caso.entradas) + ",,,,,");
            }
            for (ErrorValidacion error : errores) {
                filas.add(csv(caso.nombre) + "," + csv(caso.familia) + "," + csv(caso.entradas) + "," + csv(error.getError()) + "," + csv(error.getPrefijo()) + "," + csv(error.getCampo()) + "," + csv(error.getPropiedad() == null ? "" : error.getPropiedad()) + "," + csv(error.getParametro() == null ? "" : error.getParametro()));
            }
        }
        Files.write(Paths.get(args[0], "validaciones303-java.csv"), filas, StandardCharsets.UTF_8);
        System.out.println("Validaciones303: " + casos.size() + " casos, " + filas.size() + " filas");
        System.exit(0);
    }
}
