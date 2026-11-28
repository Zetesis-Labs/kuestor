import java.io.InputStream;
import java.nio.file.*;
import java.nio.charset.StandardCharsets;
import java.sql.*;
import java.util.*;
import net.bizkaia.bila.n4li.entidades.*;
import net.bizkaia.bila.n4li.utils.*;
import net.bizkaia.bila.n4li.idioma.LocaleAplicacion;
import net.bizkaia.yb25bezd.entidades.*;
import net.bizkaia.yb25bezd.negocio.interfaces.impl.DeclaracionModeloNegocioImp;
import net.bizkaia.yb25bezd.persistencia.PersistenceService;
public final class EnsayoFormatosIVA {
    private static void copiarRecurso(String nombre, Path destino) throws Exception {
        try (InputStream entrada = EnsayoFormatosIVA.class.getResourceAsStream("/" + nombre)) {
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
        copiarRecurso("modeloYB25BEZD.sqlite", carpeta.resolve("modeloYB25BEZD.sqlite"));
        CargaInicial.setCarpetaBasesDatos(carpeta.toFile());
        CargaInicial.setFicheroConfiguracion(Paths.get(System.getProperty("user.home"), "BFA", "BFAConfig.txt").toFile());
        CargaInicial.iniciarLog(carpeta.resolve("bila.log").toString());
        CargaInicial.crearTablasPlataformaUsuario();
        CargaInicial.crearTablasInstalacionUsuario();
        try (Connection conexion = DriverManager.getConnection("jdbc:sqlite:" + ConstantesLib.BD_INSTALACION_USUARIO);
             PreparedStatement sentencia = conexion.prepareStatement(
                 "INSERT INTO TBN4_INSTALACION (IDENTIFICADOR_PAQUETE, VERSION_INSTALADA) VALUES (?, ?)")) {
            sentencia.setString(1, "YB25BEZD");
            sentencia.setString(2, System.getProperty("bila.versionIVA", "1.1.1"));
            sentencia.executeUpdate();
            sentencia.setString(1, "N4BILA");
            sentencia.setString(2, "1.1.62");
            sentencia.executeUpdate();
        }
        CargaInicial.cargarBaseDatosEstaticas();
    }

    private static void aplicar(Object objeto, Properties entrada, String prefijo) throws Exception {
        for (String clave : entrada.stringPropertyNames()) {
            if (!clave.startsWith(prefijo + ".")) continue;
            String propiedad = clave.substring(prefijo.length() + 1);
            String setter = "set" + Character.toUpperCase(propiedad.charAt(0)) + propiedad.substring(1);
            java.lang.reflect.Method metodo = null;
            for (java.lang.reflect.Method candidato : objeto.getClass().getMethods()) {
                if (candidato.getName().equals(setter) && candidato.getParameterTypes().length == 1) metodo = candidato;
            }
            if (metodo == null) throw new IllegalArgumentException("Propiedad desconocida: " + clave);
            Class<?> tipo = metodo.getParameterTypes()[0];
            String texto = entrada.getProperty(clave);
            Object valor;
            if (tipo == BigDecimalBila.class) valor = new BigDecimalBila(new java.math.BigDecimal(texto).setScale(Math.max(2, new java.math.BigDecimal(texto).scale())).toPlainString());
            else if (tipo == String.class) valor = texto;
            else if (tipo == boolean.class) { if (!texto.equals("true") && !texto.equals("false")) throw new IllegalArgumentException(clave); valor = Boolean.valueOf(texto); }
            else if (tipo == int.class) valor = Integer.valueOf(texto);
            else if (tipo == long.class) valor = Long.valueOf(texto);
            else throw new IllegalArgumentException("Tipo no admitido: " + clave);
            metodo.invoke(objeto, valor);
        }
    }

    private static void inventariar(Path salida, Object[] objetos, String[] nombres) throws Exception {
        TreeSet<String> filas = new TreeSet<String>();
        for (int i = 0; i < objetos.length; i++) {
            for (java.lang.reflect.Method metodo : objetos[i].getClass().getMethods()) {
                if (!metodo.getName().startsWith("set") || metodo.getParameterTypes().length != 1) continue;
                String propiedad = metodo.getName().substring(3);
                filas.add(nombres[i] + "." + Character.toLowerCase(propiedad.charAt(0)) + propiedad.substring(1) + "\t" + metodo.getParameterTypes()[0].getName());
            }
        }
        Files.write(salida.resolve("tipos-publicos.tsv"), filas, StandardCharsets.UTF_8);
    }

    private static TreeMap<String, String> observarCalculos(Object comun, Object especifica) throws Exception {
        TreeMap<String, String> valores = new TreeMap<String, String>();
        Object[] objetos = {comun, especifica};
        String[] prefijos = {"comun", "especifica"};
        for (int i = 0; i < objetos.length; i++) {
            for (java.lang.reflect.Method metodo : objetos[i].getClass().getMethods()) {
                if (metodo.getParameterTypes().length != 0 || !metodo.getName().startsWith("get") || metodo.getReturnType() != BigDecimalBila.class) continue;
                String nombre = metodo.getName().substring(3);
                Object valor = metodo.invoke(objetos[i]);
                valores.put(prefijos[i] + "." + Character.toLowerCase(nombre.charAt(0)) + nombre.substring(1), String.valueOf(valor));
            }
        }
        return valores;
    }

    private static DeclaracionCompleta construir(Path salida, Properties entrada, String modelo, int ejercicio, long id) throws Exception {
        for (String clave : entrada.stringPropertyNames()) {
            if (!clave.matches("(comun|especifica|iva|declarante|facturas|cabecera|presentacion|actividad|telefono|correo|prorrata[1-9][0-9]*)\\.[A-Za-z][A-Za-z0-9]*")) throw new IllegalArgumentException("Entrada desconocida: " + clave);
        }
        CabeceraDeclaracion cabecera = new CabeceraDeclaracion();
        cabecera.setId(id); cabecera.setIdModelo(modelo); cabecera.setIdEjercicio(ejercicio);
        cabecera.setIdPeriodo(modelo.equals("303") ? "1T" : "0A");
        cabecera.setPaquete("YB25BEZD"); cabecera.setNifDeclarante("00000000T");
        aplicar(cabecera, entrada, "cabecera");
        Declarante obligado = new Declarante();
        obligado.setTelefonos(javafx.collections.FXCollections.<Telefono>observableArrayList()); obligado.setEmails(javafx.collections.FXCollections.<Email>observableArrayList()); obligado.setActividades(javafx.collections.FXCollections.<Actividad>observableArrayList());
        obligado.setNif("00000000T"); obligado.setNombre("ANA"); obligado.setApellido1("PRUEBA"); obligado.setApellido2("GOMEZ");
        obligado.setDatosEspecificosDeclaracionIVA(new DatosEspecificosDeclaracionIVA());
        obligado.getDatosEspecificosDeclaracionIVA().setGeneral(true);
        obligado.getDatosEspecificosDeclaracionIVA().setVivoEnBizkaia(true);
        if (entrada.containsKey("telefono.textoTelefono")) {
            Telefono telefono = new Telefono(); telefono.setMarcaDefecto(true);
            aplicar(telefono, entrada, "telefono"); obligado.getTelefonos().add(telefono);
        }
        if (entrada.containsKey("correo.textoEmail")) {
            Email correo = new Email(); correo.setMarcaDefecto(true);
            aplicar(correo, entrada, "correo"); obligado.getEmails().add(correo);
        }
        Actividad actividad = new Actividad();
        aplicar(actividad, entrada, "actividad");
        actividad.setActividadPrincipal(true);
        obligado.getActividades().add(actividad);
        DeclaracionModelo comun = new DeclaracionModelo(obligado, cabecera);
        aplicar(comun, entrada, "comun");
        aplicar(obligado, entrada, "declarante");
        aplicar(obligado.getDatosEspecificosDeclaracionIVA(), entrada, "iva");
        Object especifica;
        if (modelo.equals("303")) {
            DeclaracionModelo303 entidad = new DeclaracionModelo303();
            entidad.setIdDeclaracion(id); entidad.setSinAct(true); especifica = entidad;
        } else {
            DeclaracionModelo390 entidad = new DeclaracionModelo390();
            entidad.setIdDeclaracion(id); especifica = entidad;
        }
        aplicar(especifica, entrada, "especifica");
        if (Files.exists(salida.resolve("preparar"))) {
            if (!modelo.equals("303")) throw new IllegalArgumentException("Preparación Java disponible sólo para 303");
            TreeMap<String, String> antes = observarCalculos(comun, especifica);
            EnsayoIVACalculos.preparar303(comun, (DeclaracionModelo303) especifica);
            TreeMap<String, String> despues = observarCalculos(comun, especifica);
            List<String> cambios = new ArrayList<String>();
            cambios.add("propiedad\tantes\tdespues");
            for (String clave : despues.keySet()) {
                if (!Objects.equals(antes.get(clave), despues.get(clave))) cambios.add(clave + "\t" + antes.get(clave) + "\t" + despues.get(clave));
            }
            Files.write(salida.resolve("calculos-" + id + ".tsv"), cambios, StandardCharsets.UTF_8);
        }
        PersistenceService.getInstance().create("DATOS_DECLARACION_MODELO", comun);
        PersistenceService.getInstance().create("DATOS_DECLARACION_" + modelo, especifica);
        if (modelo.equals("390")) {
            DeclaracionModeloFacturas facturas = new DeclaracionModeloFacturas();
            facturas.setIdDeclaracion(id);
            aplicar(facturas, entrada, "facturas");
            PersistenceService.getInstance().create("DATOS_DECLARACION_FACTURAS_390", facturas);
        }
        TreeSet<Integer> posiciones = new TreeSet<Integer>();
        for (String clave : entrada.stringPropertyNames()) {
            if (clave.matches("prorrata[1-9][0-9]*\\.cnae")) posiciones.add(Integer.parseInt(clave.substring(8, clave.indexOf('.'))));
        }
        for (int i : posiciones) {
            String prefijo = "prorrata" + i;
            if (!entrada.containsKey(prefijo + ".cnae")) continue;
            Prorrata prorrata = new Prorrata();
            prorrata.setId(id); prorrata.setOrden(i);
            aplicar(prorrata, entrada, prefijo);
            PersistenceService.getInstance().create("DATOS_PRORRATAS", prorrata);
        }
        DeclaracionCompleta completa = new DeclaracionCompleta();
        completa.setDeclaracion(comun); completa.setCabeceraDeclaracion(cabecera);
        DatosPresentacion presentacion = new DatosPresentacion();
        aplicar(presentacion, entrada, "presentacion");
        completa.setDatosPresentacion(presentacion);
        inventariar(salida, new Object[]{comun, especifica, obligado, obligado.getDatosEspecificosDeclaracionIVA(), cabecera, presentacion, actividad}, new String[]{"comun", "especifica", "declarante", "iva", "cabecera", "presentacion", "actividad"});
        return completa;
    }

    public static void main(String[] args) throws Exception {
        if (args.length != 1) throw new IllegalArgumentException("Uso: EnsayoFormatosIVA directorio-salida");
        Path salida = Paths.get(args[0]);
        Files.createDirectories(salida);
        Properties entrada = new Properties();
        if (Files.exists(salida.resolve("entrada.properties"))) {
            try (java.io.Reader lector = Files.newBufferedReader(salida.resolve("entrada.properties"), StandardCharsets.UTF_8)) { entrada.load(lector); }
        }
        prepararBases();
        LocaleAplicacion.setIdioma(Files.exists(salida.resolve("euskera")) ? "EU" : "ES");
        String modelo = System.getProperty("bila.modeloIVA", "303");
        int ejercicio = Integer.parseInt(System.getProperty("bila.ejercicioIVA", modelo.equals("303") ? "2026" : "2025"));
        DeclaracionModeloNegocioImp negocio = new DeclaracionModeloNegocioImp();
        negocio.crearTablasModeloUsuario();
        ArrayList<DeclaracionCompleta> declaraciones = new ArrayList<DeclaracionCompleta>();
        declaraciones.add(construir(salida, entrada, modelo, ejercicio, 1));
        for (int numero = 2; Files.exists(salida.resolve("entrada" + numero + ".properties")); numero++) {
            Properties segunda = new Properties();
            try (java.io.Reader lector = Files.newBufferedReader(salida.resolve("entrada" + numero + ".properties"), StandardCharsets.UTF_8)) { segunda.load(lector); }
            declaraciones.add(construir(salida, segunda, modelo, ejercicio, numero));
        }
        if (!negocio.generarFicheroDatos(declaraciones, salida.toString())) { Files.copy(Paths.get(ConstantesLib.BD_PLATAFORMA).getParent().resolve("bila.log"), salida.resolve("bila.log"), StandardCopyOption.REPLACE_EXISTING); throw new AssertionError("BFADAT no generado"); }
        System.out.println("BFADAT=" + Files.size(salida.resolve("BFADAT.txt")));
        System.exit(0);
    }
}
