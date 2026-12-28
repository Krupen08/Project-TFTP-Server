import java.io.*;
import io.vertx.core.Vertx;
import io.vertx.ext.web.Router;

public class Main
{

    public static void main(String[] args) throws IOException
    {
        GoProcess go = new GoProcess();
        Vertx vertx = Vertx.vertx();
        vertx.deployVerticle(new HttpVerticle())
                .onSuccess(id -> System.out.println("Http Server on port 8080"))
                .onFailure(Throwable::printStackTrace);

    }
}
