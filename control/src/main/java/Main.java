import java.io.*;
import io.vertx.core.Vertx;
import io.vertx.ext.web.Router;



public class Main
{

    public static void main(String[] args) throws IOException
    {
        GoProcess go = new GoProcess();
        Vertx vertx = Vertx.vertx();
        Router router = Router.router(vertx);

        router.get("/start").handler(ctx ->
                vertx.executeBlocking(
                                () -> go.send("start"))
                        .onSuccess(reply -> ctx.response()
                                .putHeader("content-type", "application/json")
                                .end(reply))

                        .onFailure(ctx :: fail));

        router.get("/stop").handler(ctx ->
                vertx.executeBlocking( () ->
                                go.send("stop"))
                        .       onSuccess(reply ->
                                    ctx.response()
                                            .putHeader("content-type", "application/json")
                                            .end(reply))
                                .onFailure(ctx :: fail));

        vertx.createHttpServer().
                requestHandler(router).
                listen(8080)
                .onSuccess(server -> System.out.println("HTTP server started on port 8080"))
                .onFailure(Throwable::printStackTrace);


    }
}
