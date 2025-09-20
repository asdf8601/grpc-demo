import grpc

from concurrent import futures

from grpc_health.v1 import health, health_pb2, health_pb2_grpc
from grpc_reflection.v1alpha import reflection

from service import DemoService
from demo.v1 import hello_pb2_grpc as pbg


PORT = 50051

def build_server():
    options = [
        ("grpc.max_receive_message_length", 32 * 1024 * 1024),
        ("grpc.max_send_message_length",    32 * 1024 * 1024),
        ("grpc.keepalive_time_ms", 30_000),
        ("grpc.keepalive_timeout_ms", 10_000),
        ("grpc.http2.max_pings_without_data", 0),
        ("grpc.http2.min_time_between_pings_ms", 10_000),
        ("grpc.http2.min_ping_interval_without_data_ms", 10_000),
    ]
    server = grpc.server(
        futures.ThreadPoolExecutor(max_workers=8),
        options=options,
        compression=grpc.Compression.Gzip,
    )

    pbg.add_DemoServicer_to_server(DemoService(), server)

    # serving status
    hs = health.HealthServicer()
    hs.set("", health_pb2.HealthCheckResponse.SERVING)
    hs.set("demo.v1.Demo", health_pb2.HealthCheckResponse.SERVING)
    health_pb2_grpc.add_HealthServicer_to_server(hs, server)

    # reflection (grpcurl)
    service_names = ("demo.v1.Demo", reflection.SERVICE_NAME)
    reflection.enable_server_reflection(service_names, server)

    server.add_insecure_port(f"[::]:{PORT}")

    return server


def main():
    import logging
    import signal
    import sys

    logging.basicConfig(level=logging.INFO)
    server = build_server()
    server.start()
    logging.info("gRPC server at %d", PORT)


    def shutdown(*_):
        logging.info("Shutting down…")
        server.stop(grace=5).wait()
        sys.exit(0)

    signal.signal(signal.SIGINT, shutdown)
    signal.signal(signal.SIGTERM, shutdown)

    server.wait_for_termination()

if __name__ == "__main__":
    main()
