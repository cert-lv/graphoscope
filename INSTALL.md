## Hardware requirements

As the service doesn't actively store all the results from the data sources,
there is no need for a large disk space.
An average server with `4GB RAM` and `50GB HDD` will be good enough to start.


## Get the source code for the dev. environment

Create directories and copy the source in there:
```sh
mkdir -p /opt/go/src/github.com/cert-lv
cd /opt/go/src/github.com/cert-lv
git clone https://github.com/cert-lv/graphoscope
```

`Makefile` and `Docker` are used to test, build and deploy Graphoscope.

```sh
cd /opt/go/src/github.com/cert-lv/graphoscope/
cp Makefile.example Makefile
cp Dockerfile.example Dockerfile
cp docker-compose.yaml.example docker-compose.yaml
```
and edit `Makefile`s according to your needs:
set a `REMOTE` variable to your remote user and host,
replace `docker` command with `podman` in case it's being used in your system.


## Development host setup

Configure a Graphoscope service:
```sh
cd /opt/go/src/github.com/cert-lv/graphoscope/
mkdir ideas
cp .env.example .env
chmod 600 .env
```
Edit `.env` and set unique credentials and keys for your dev. server.
Edit `graphoscope.yaml` according to your needs.
Most probably you want to edit host and files paths.

Run:
```sh
docker-compose up -d mongodb
make run-go
```
Open in a browser: `https://server:8000`, where **server** is your host IP.


## Production server setup locally

Download the latest release from https://github.com/cert-lv/graphoscope/releases
and run with correct paths:
```sh
mkdir /opt/graphoscope && cd /opt/graphoscope
gunzip -c /path/graphoscope-linux-amd64-*.tar.gz | docker load
```
Create required files in `/opt/graphoscope/`:

- copy `.env.example` as `.env`
- copy `graphoscope.yaml.example` as `graphoscope.yaml`
- copy `docker-compose.yaml.example` as `docker-compose.yaml`
- copy `docker-init-mongo.js`
- make directory `certs` and put repo's SSL/TLS cert/key in there

Edit `graphoscope.yaml` according to your needs and paths, define SSL/TLS cert
to enable HTTPS, set `environment: prod`.

Edit `.env` and set unique credentials and keys for your server.

Start the service:
```sh
docker-compose up -d
```
Now there is an HTTPS service running on port `TCP 443` by default.
If there are no errors - replace default `graphoscope.crt` and `graphoscope.key`
with your own HTTPS cert & key and restart a Graphoscope service:
```sh
docker-compose restart
```

It is useful from time to time to remove all dangling docker images to free disk space:
```sh
docker image prune
docker volume prune
```

## Production server setup remotely

Edit `REMOTE` and `REMOTE_PATH` in `Makefile` and run:
```sh
make save
make install-remote
```
Copy valid SSL/TLS cert/key to the remote `REMOTE_PATH`.
Edit remote `graphoscope.yaml` according to your needs and paths,
define SSL/TLS cert to enable HTTPS, set `environment: prod`.

Edit `.env` and set unique credentials and keys for your server.

```sh
make update-remote
```

## Updating

To update a local installation download the latest release from
https://github.com/cert-lv/graphoscope/releases, update `graphoscope.yaml`
if its structure was changed and run with correct paths:
```sh
gunzip -c /path/graphoscope-linux-amd64-*.tar.gz | docker load

cd /opt/graphoscope
make update
```
or update a remote server from a dev. environment:
```sh
make save
make update-remote
```

## Postinstallation setup

Sign up to the Web GUI, press top-right **Options** icon and follow
the documentation section `Administration` to set administrators and
connect your own data sources. After that in `/etc/graphoscope/graphoscope.yaml`
you can set `environment: prod` and restart the Graphoscope service.
