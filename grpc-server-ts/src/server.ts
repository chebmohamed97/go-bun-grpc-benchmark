import * as grpc from "@grpc/grpc-js";
import * as protoLoader from "@grpc/proto-loader";
import * as health from "grpc-health-check";
import computeProtoPath from "../../proto/compute.proto" with { type: "file" };

const packageDefinition = protoLoader.loadSync(computeProtoPath, {
  keepCase: false,
  longs: String,
  enums: String,
  defaults: true,
  oneofs: true,
});
const compute = grpc.loadPackageDefinition(packageDefinition).compute as {
  Compute: grpc.ServiceClientConstructor;
};

const square: grpc.handleUnaryCall<{ value: string }, { result: string }> = (
  call,
  callback,
) => {
  const value = BigInt(call.request.value);
  callback(null, { result: (value * value).toString() });
};

const server = new grpc.Server();
server.addService(compute.Compute.service, { square });

const healthImplementation = new health.HealthImplementation({
  "": "SERVING",
});
healthImplementation.addToServer(server);

const address = process.env.GRPC_ADDR ?? "0.0.0.0:50051";
server.bindAsync(
  address,
  grpc.ServerCredentials.createInsecure(),
  (error, port) => {
    if (error) {
      console.error("listen failed", error);
      process.exitCode = 1;
      return;
    }

    console.log(`gRPC server listening address=${address} port=${port}`);
  },
);
