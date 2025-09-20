import grpc

import time
from demo.v1 import hello_pb2 as pb
from demo.v1 import hello_pb2_grpc as pbg


# # “Bulkhead” para I/O externo (evitas saturar el pool del servidor)
# _io_pool = ThreadPoolExecutor(max_workers=1)
#
# # CPU pesado -> procesoso separados (no bloquees el GIL)
# _cpu_pool = ProcessPoolExecutor(max_workers=4)


def time_budget(context, cap=2.0, safety=0.05) -> float:
    rem = max(0, context.time_remaining() or cap)
    return max(0, min(rem - safety, cap))

INVALID_ARGUMENT = grpc.StatusCode.INVALID_ARGUMENT
DEADLINE_EXCEEDED = grpc.StatusCode.DEADLINE_EXCEEDED


class DemoService(pbg.DemoServicer):
    def SayHello(self, request, context):
        t0 = time.perf_counter()
        name = request.name

        # validate
        if not name:
            return context.abort(INVALID_ARGUMENT, "Name was empty")
        # timeout
        budget = time_budget(context)
        if budget <= 0 or not context.is_active():
            context.abort(DEADLINE_EXCEEDED, "No time left")

        elapsed_ms = int((time.perf_counter() - t0) * 1000)
        context.set_trailing_metadata([("processing-ms", str(elapsed_ms))])

        return pb.HelloReply(message=f"hi {request.name}")

    def Subscribe(self, request, context):
        raise NotImplementedError

    def Chat(self, request_iterator, context):
        raise NotImplementedError
