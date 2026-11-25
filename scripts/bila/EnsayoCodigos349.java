import java.awt.image.BufferedImage;
import java.nio.charset.StandardCharsets;
import java.nio.file.*;
import java.io.*;
import java.util.*;
import java.util.zip.*;
import javax.imageio.ImageIO;
import com.google.zxing.*;
import com.google.zxing.common.HybridBinarizer;
import com.google.zxing.pdf417.PDF417Reader;
import com.google.zxing.pdf417.PDF417ResultMetadata;
import net.bizkaia.bila.n4lm.utils.PDFTools;
import net.bizkaia.bila.n4li.utils.FileUtils;

public final class EnsayoCodigos349 {
    private static byte[] decodificar(List<Path> imagenes, String origen) throws Exception {
        ByteArrayOutputStream datos = new ByteArrayOutputStream();
        for (int i = 0; i < imagenes.size(); i++) {
            BufferedImage img = ImageIO.read(imagenes.get(i).toFile());
            int w = img.getWidth(), h = img.getHeight();
            BinaryBitmap bmp = new BinaryBitmap(new HybridBinarizer(new RGBLuminanceSource(w,h,img.getRGB(0,0,w,h,null,0,w))));
            Map<DecodeHintType,Object> hints = new EnumMap<>(DecodeHintType.class);
            hints.put(DecodeHintType.CHARACTER_SET, "ISO-8859-1");
            Result r = new PDF417Reader().decode(bmp, hints);
            PDF417ResultMetadata m = (PDF417ResultMetadata)r.getResultMetadata().get(ResultMetadataType.PDF417_EXTRA_METADATA);
            if(m == null || m.getSegmentIndex()!=i || !m.getFileId().equals("001000001") || m.isLastSegment()!=(i==imagenes.size()-1)) {
                throw new AssertionError(origen+": macro incorrecto: "+(m==null?"null":m.getFileId()+"/"+m.getSegmentIndex()+"/"+m.isLastSegment()));
            }
            datos.write(r.getText().getBytes(StandardCharsets.ISO_8859_1));
        }
        return datos.toByteArray();
    }
    private static byte[] contenido(byte[] zip) throws Exception {
        ZipInputStream in = new ZipInputStream(new ByteArrayInputStream(zip));
        ZipEntry e = in.getNextEntry();
        if(e==null || !e.getName().equals("fichSoporte00000000T")) throw new AssertionError("nombre ZIP incorrecto");
        ByteArrayOutputStream out = new ByteArrayOutputStream();
        byte[] b = new byte[8192]; int n;
        while((n=in.read(b))!=-1) out.write(b,0,n);
        if(in.getNextEntry()!=null) throw new AssertionError("ZIP con entradas sobrantes");
        in.close(); return out.toByteArray();
    }
    public static void main(String[] args) throws Exception {
        Ensayo349.prepararBases();
        Path base = Paths.get(args[0]);
        net.bizkaia.bila.n4li.utils.CargaInicial.setCarpetaTemp(base.toFile());
        List<String> lineas = Files.readAllLines(base.resolve("host.txt"),StandardCharsets.ISO_8859_1);
        ArrayList<String> conControl = PDFTools.anadeRegControl(new ArrayList<>(lineas));
        byte[] esperado = String.join("\r\n",conControl).getBytes(StandardCharsets.ISO_8859_1);
        List<Path> imagenes = new ArrayList<>();
        for(int i=0;Files.exists(base.resolve("go-"+i+".png"));i++) imagenes.add(base.resolve("go-"+i+".png"));
        if(imagenes.isEmpty()) throw new AssertionError("faltan códigos Go");
        byte[] go = contenido(decodificar(imagenes,"Go"));
        if(!Arrays.equals(go,esperado)) {
            Files.write(base.resolve("go-host-control.txt"),go);
            Files.write(base.resolve("java-host-control.txt"),esperado);
            throw new AssertionError("contenido/control Go distinto del original");
        }
        Path fichero = base.resolve("fichSoporte00000000T");
        Files.write(fichero,esperado);
        Path zip = base.resolve("original.zip");
        FileUtils.compress(fichero.toFile(),zip.toFile(),false);
        ArrayList<String> rutas = PDFTools.generarCodigosBidimen(zip.toString(),8,440,240);
        List<Path> originales = new ArrayList<>();
        for(String ruta:rutas) originales.add(Paths.get(ruta));
        if(originales.isEmpty()) throw new AssertionError("original no generó códigos");
        if(!Arrays.equals(contenido(decodificar(originales,"BILA")),esperado)) throw new AssertionError("contenido original no reconstruido");
        System.out.println("PASS PDF417: Go "+imagenes.size()+" segmentos, BILA "+originales.size()+" segmentos; ZXing reconstruye idéntico HOST/control y macro");
    }
}
