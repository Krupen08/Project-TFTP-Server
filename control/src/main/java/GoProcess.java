
import java.io.*;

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

    public synchronized String send(String command) throws IOException
    {
        toGo.write("{\"command\":\"" + command + "\"}\n");
        toGo.flush();
        return fromGo.readLine();
    }

    public static void main(String[] args) throws IOException
    {

        GoProcess go = new GoProcess();
        System.out.println(go.send("start"));
        System.out.println("Press enter to stop the server");
        System.in.read();
        System.out.println(go.send("stop"));
    }
}
