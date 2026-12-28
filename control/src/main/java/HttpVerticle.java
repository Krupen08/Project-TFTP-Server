import io.vertx.core.AbstractVerticle;
import io.vertx.ext.auth.JWTOptions;
import io.vertx.ext.web.Router;
import io.vertx.core.json.JsonObject;
import io.vertx.ext.auth.PubSecKeyOptions;
import io.vertx.ext.auth.jwt.JWTAuth;
import io.vertx.ext.auth.jwt.JWTAuthOptions;
import io.vertx.ext.web.handler.JWTAuthHandler;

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
                .handler(ctx ->
                vertx.executeBlocking(
                                () -> go.send("start"))
                        .onSuccess(reply -> ctx.response()
                                .putHeader("content-type", "application/json")
                                .end(reply))

                        .onFailure(ctx :: fail));


        router.get("/stop")
                .handler(guard)
                .handler(ctx ->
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