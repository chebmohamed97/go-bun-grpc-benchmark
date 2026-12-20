FROM scratch

COPY dist /usr/local/bin/grpc-server

ENV GRPC_ADDR=:50051
EXPOSE 50051
USER 65532:65532
ENTRYPOINT ["/usr/local/bin/grpc-server"]
