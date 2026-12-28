import io.vertx.core.AbstractVerticle;
import io.vertx.ext.web.Router;

public class HttpVerticle extends AbstractVerticle {

    @Override
    public void start() throws Exception {
        GoProcess go = new GoProcess();
        Router router = Router.router(vertx);

        // move your /start and /stop routes here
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
                listen(8080);

    }
}