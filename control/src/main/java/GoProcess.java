
import java.io.*;
import io.vertx.core.json.JsonObject;

public class GoProcess
{
    private final BufferedReader fromGo;
    private final BufferedWriter toGo;


    public GoProcess() throws IOException
    {
        ProcessBuilder pb = new ProcessBuilder("/home/krupen-patel/GoJavaIntegration/server/tftp-server");
        pb.directory(new File("/home/krupen-patel/GoJavaIntegration/server"));
        pb.redirectError(ProcessBuilder.Redirect.INHERIT);
        Process go = pb.start();

        toGo = new BufferedWriter(new OutputStreamWriter(go.getOutputStream()));
        fromGo = new BufferedReader(new InputStreamReader(go.getInputStream()));

    }

    public synchronized String send(JsonObject request) throws IOException
    {
        toGo.write(request.encode() + "\n");
        toGo.flush();
        return fromGo.readLine();
    }

}
