# Make an image with only the application

The compiler is needed to build the program, and not to run it. A Dockerfile with two stages builds in one image, and copies only the result to another. What is not in the image can not have a vulnerability, and can not help who gets in.

Run every command on `lab-cp`.

## 1. See what is there

```bash
cd /opt/app
cat Dockerfile
sudo podman images
```

The image `app:1.0` has more than 100 MB, for a very small program.

## 2. Change the Dockerfile

```bash
sudo vi Dockerfile
```

Give the first stage a name, and add the second one:

```dockerfile
FROM docker.io/library/alpine:3.22.1 AS build
RUN apk add --no-cache gcc musl-dev
COPY main.c /src/main.c
RUN gcc -static -o /app /src/main.c

FROM scratch
COPY --from=build /app /app
USER 1000
CMD ["/app"]
```

Or write the file without an editor:

```bash
sudo tee Dockerfile > /dev/null <<'EOF'
FROM docker.io/library/alpine:3.22.1 AS build
RUN apk add --no-cache gcc musl-dev
COPY main.c /src/main.c
RUN gcc -static -o /app /src/main.c

FROM scratch
COPY --from=build /app /app
USER 1000
CMD ["/app"]
EOF
```

- `scratch` is the empty image
- `COPY --from=build` takes the file from the first stage
- `USER` must be in the last stage. `scratch` has no names of users, so use the number

## 3. Build and save it

```bash
sudo podman build -t app:2.0 .
sudo rm -f /opt/app.tar
sudo podman save --format oci-archive -o /opt/app.tar app:2.0
```

## 4. Confirm

```bash
sudo podman run --rm app:2.0
sudo podman images
sudo podman run --rm app:2.0 sh
```

The first command says `the application works, user 1000`, and the image has less than 1 MB. The last one fails, because the image has no shell.

## Good to know

- `scratch` works here because of `-static`: the program has its libraries inside. If yours needs more, such as the certificates or the time zones, use a distroless image.
- Only the last stage is in the image. A password in the first stage does not go with it, but a password in a layer of the last one stays there, even if a later layer deletes it.
- Use a fixed version of the base, such as `alpine:3.22.1`, and not `latest`. With a digest, `@sha256:...`, it can never change.
- To look inside a container with no shell, use `kubectl debug` with another image.

## Read more

- [Building best practices](https://docs.docker.com/build/building/best-practices/)
- [Multi-stage builds](https://docs.docker.com/build/building/multi-stage/)
