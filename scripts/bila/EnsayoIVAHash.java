import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.Paths;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;
import net.bizkaia.bila.n4li.utils.FileUtils;

public final class EnsayoIVAHash {
    public static void main(String[] args) throws Exception {
        Path salida = Paths.get(args[0]);
        Files.createDirectories(salida);
        List<String> resultados = new ArrayList<String>();
        resultados.add("longitud,prefijo,hash_java");
        String prefijo = String.format("%-64s", "BIZKAIKO FORU ALDUNDIA");
        for (int longitud : new int[]{0, 1, 55, 56, 60, 63, 64, 65, 119, 120, 124, 127, 128, 20668}) {
            byte[] contenido = new byte[longitud];
            Arrays.fill(contenido, (byte)'a');
            Path fichero = salida.resolve("hash-" + longitud + ".txt");
            Files.write(fichero, contenido);
            String hash = FileUtils.updateHashV2(fichero.toFile(), prefijo, StandardCharsets.ISO_8859_1);
            resultados.add(longitud + ",BIZKAIKO FORU ALDUNDIA(64)," + hash);
            System.out.println(longitud + "=" + hash);
        }
        Files.write(salida.resolve("hash-java.csv"), resultados, StandardCharsets.UTF_8);
        System.exit(0);
    }
}
