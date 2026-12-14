# httprobe

Take a list of domains and probe for working http and https servers.

**This is a fork of [tomnomnom/httprobe](https://github.com/tomnomnom/httprobe).** The tool is Tom Hudson's ([@tomnomnom](https://github.com/tomnomnom)). The changes described below are the only difference from upstream master.

## Why this fork exists

Upstream's newest release is v0.2, tagged in 2022, and two fixes have been sitting on master untagged since then: domains with uppercase letters are lowercased before probing, and `--prefer-https` actually works. `go install github.com/tomnomnom/httprobe@latest` resolves to v0.2, so anyone installing the usual way still gets the 2022 code without either fix. This fork is tagged v0.3.0 and carries both of them, plus the two changes below.

## What this fork changes

**Status codes, and filtering on them.** `-status-code` prints the code after the URL, `-mc` keeps only the codes you name, and `-fc` drops the ones you don't want. Before this, a 200 and a 403 looked identical in the output.

```
▶ cat domains.txt | httprobe -status-code -mc 200,301
https://example.com [200]
http://example.com [301]
```

**Stable output order.** Results used to be printed in the order the probes finished, so two runs over the same input gave two different files. They are sorted now, which makes a diff between two runs mean something.

## Install

Binaries for linux, macOS and windows are on the [releases page](https://github.com/ahmed-diaa-cyber/httprobe/releases). To build from source:

```
▶ git clone https://github.com/ahmed-diaa-cyber/httprobe
▶ cd httprobe && go build
```

The module path is still `github.com/tomnomnom/httprobe`, so `go install github.com/tomnomnom/httprobe@latest` installs upstream's v0.2, not this fork.

## Basic Usage

httprobe accepts line-delimited domains on `stdin`:

```
▶ cat recon/example/domains.txt
example.com
example.edu
example.net
▶ cat recon/example/domains.txt | httprobe
http://example.com
http://example.net
http://example.edu
https://example.com
https://example.edu
https://example.net
```

## Extra Probes

By default httprobe checks for HTTP on port 80 and HTTPS on port 443. You can add additional
probes with the `-p` flag by specifying a protocol and port pair:

```
▶ cat domains.txt | httprobe -p http:81 -p https:8443
```

## Concurrency

You can set the concurrency level with the `-c` flag:

```
▶ cat domains.txt | httprobe -c 50
```

## Timeout

You can change the timeout by using the `-t` flag and specifying a timeout in milliseconds:

```
▶ cat domains.txt | httprobe -t 20000
```

## Skipping Default Probes

If you don't want to probe for HTTP on port 80 or HTTPS on port 443, you can use the
`-s` flag. You'll need to specify the probes you do want using the `-p` flag:

```
▶ cat domains.txt | httprobe -s -p https:8443
```

## Prefer HTTPS

Sometimes you don't care about checking HTTP if HTTPS is working. You can do that with the `--prefer-https` flag:

```
▶ cat domains.txt | httprobe --prefer-https
```

## Docker

Build the docker container:

```
▶ docker build -t httprobe .
```

Run the container, passing the contents of a file into stdin of the process inside the container. `-i` is required to correctly map `stdin` into the container and to the `httprobe` binary.

```
▶ cat domains.txt | docker run -i httprobe <args>
```

