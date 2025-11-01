FROM ubuntu:latest
LABEL authors="caiog"

ENTRYPOINT ["top", "-b"]