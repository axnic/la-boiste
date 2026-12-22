FROM alpine:3.21 AS b
RUN echo built > /out.txt

FROM alpine:3.21
COPY --from=b /out.txt /out.txt
COPY hello.txt /hello.txt
CMD ["cat", "/out.txt"]
