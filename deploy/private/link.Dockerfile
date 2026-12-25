FROM alpine:3.23
RUN apk add --no-cache openssh-client && adduser -D -u 10001 link && mkdir /socket && chown 10001:10001 /socket
USER 10001:10001
ENTRYPOINT ["ssh","-NT","-F","/dev/null","-o","BatchMode=yes","-o","ExitOnForwardFailure=yes","-o","ServerAliveInterval=20","-o","ServerAliveCountMax=3","-o","StreamLocalBindUnlink=yes","-o","HostKeyAlias=ravshan-front","-o","HostKeyAlgorithms=ssh-ed25519","-o","StrictHostKeyChecking=yes","-o","UserKnownHostsFile=/keys/known_hosts","-o","IdentitiesOnly=yes","-i","/keys/id_ed25519","-R","127.0.0.1:18090:media:8090","-L","/socket/queue.sock:127.0.0.1:18091"]
