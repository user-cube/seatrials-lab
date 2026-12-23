# Build an image and save it in a file

A Dockerfile says how to make an image. `podman` and `docker` build it with the same commands.

Run every command on `lab-cp`. The files belong to `root`, so use `sudo`. Use it with every `podman` command: each user has their own images, and `podman` without `sudo` does not see the ones of `root`.

## 1. Read the Dockerfile

```bash
cd /opt/site
cat Dockerfile
```

It has no `USER`, so its containers run as `root`. `ARG VERSION=dev` is the build argument, and `ENV` keeps its value in the image.

## 2. Choose the user

```bash
sudo vi Dockerfile
```

Add the line `USER 1000` before `CMD`:

```dockerfile
FROM docker.io/library/busybox:1.37
ARG VERSION=dev
ENV VERSION=$VERSION
COPY public /www
USER 1000
EXPOSE 8080
CMD ["httpd", "-f", "-p", "8080", "-h", "/www"]
```

`USER` changes the user for the lines after it, and for the container.

## 3. Build the image

```bash
sudo podman build -t site:1.4 --build-arg VERSION=1.4 .
```

The dot at the end is the folder with the files that `COPY` can use.

## 4. Confirm

```bash
sudo podman run --rm site:1.4 id -u
sudo podman run --rm site:1.4 printenv VERSION
```

They print `1000` and `1.4`.

## 5. Save it in a file

```bash
sudo podman save --format oci-archive -o /opt/site.tar site:1.4
```

If the file already exists, delete it first with `sudo rm /opt/site.tar`.

## Good to know

- `podman images` lists the images. Podman shows `localhost/site`, because the name has no registry.
- Without `--format`, `podman save` writes the older format `docker-archive`.
- `podman push site:1.4 registry.example.com/team/site:1.4` sends an image to a registry.
- In a Pod, `securityContext.runAsUser` replaces the `USER` of the image.

## Read more

- [Images](https://kubernetes.io/docs/concepts/containers/images/)
- [Dockerfile reference](https://docs.docker.com/reference/dockerfile/)
