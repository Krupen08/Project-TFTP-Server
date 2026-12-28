import io.vertx.core.AbstractVerticle;
import io.vertx.core.json.JsonObject;
import io.vertx.ext.auth.JWTOptions;
import io.vertx.ext.auth.PubSecKeyOptions;
import io.vertx.ext.auth.jwt.JWTAuth;
import io.vertx.ext.auth.jwt.JWTAuthOptions;
import io.vertx.ext.web.Router;
import io.vertx.ext.web.handler.JWTAuthHandler;
import io.vertx.core.json.JsonArray;
import java.util.Arrays;

public class HttpVerticle extends AbstractVerticle {

    @Override
    public void start() throws Exception {
        GoProcess go = new GoProcess();
        Router router = Router.router(vertx);

        JWTAuth jwt =  JWTAuth.create(vertx, new JWTAuthOptions()
                .addPubSecKey(new PubSecKeyOptions()
                        .setAlgorithm("HS256")
                        .setBuffer(System.getenv("JWT_SECRET"))));

        JWTAuthHandler guard = JWTAuthHandler.create(jwt);


        String password = System.getenv("ADMIN_PASSWORD");

        router.get("/login").handler(ctx ->{
                String given = ctx.request().getHeader("X-Password");

                if(password != null && password.equals(given)){

                    ctx.response().end(jwt.generateToken(
                            new JsonObject().put("sub","admin"),
                            new JWTOptions().setExpiresInMinutes(30)));

                }else{

                    ctx.fail(401);

                }
        });

        // move your /start and /stop routes here
        router.get("/start")
                .handler(guard)
                .handler(ctx -> {
                    String mode = ctx.request().getParam("mode");
                    String port = ctx.request().getParam("port");


                    JsonObject request = new JsonObject()
                            .put("command", "start")
                            .put("mode", mode)
                            .put("port", port);

                    String size = ctx.request().getParam("maxSizeMB");

                    if (size != null) {
                        try {
                            request.put("maxSizeMB", Integer.parseInt(size));
                        } catch (NumberFormatException e) {
                            ctx.fail(400);   // not a number
                            return;
                        }
                    }
                    String ips = ctx.request().getParam("allowedIPs");

                    if (ips != null) {
                        request.put("allowedIPs", new JsonArray(Arrays.asList(ips.split(","))));
                    }
                    vertx.executeBlocking(() -> go.send(request))
                            .onSuccess(reply -> ctx.response()
                                    .putHeader("content-type", "application/json")
                                    .end(reply))
                            .onFailure(ctx::fail);
                });

        router.get("/stop")
                .handler(guard)
                .handler(ctx ->
                vertx.executeBlocking( () ->
                        go.send(new JsonObject().put("command","stop")))
                            .onSuccess(reply -> ctx.response()
                                    .putHeader("content-type", "application/json")
                                    .end(reply))
                            .onFailure(ctx :: fail));

        vertx.createHttpServer().
                requestHandler(router).
                listen(8080);

    }
}