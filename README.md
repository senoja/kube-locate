# kube-locate
An interactive CLI to navigate Kubernetes contexts and namespaces.  

## klo(1)
```
usage: klo <context> <namespace>
           <context | namespace-in-current-context>
           current | c (print the current context and namespace)
           (no arguments for interactive mode)
```

Written in [Blood](https://github.com/anomalyco/blood) for MacOS and Linux; the only thing it needs at runtime is `kubectl` on your path. I regularly use [kubectx and kubens](https://github.com/ahmetb/kubectx/) from the command line (thank you @ahmetb!), but always wished it worked a bit differently.

### Interactive Mode

![Interactive Mode](interactive.gif)

Without any arguments the list of available contexts is presented first, followed by the list of namespaces in that context.  

Use the up and down arrow keys or 'j' and 'k' on the home row.

### Normal Mode

![Normal Mode](normal.gif)

Provide a context and namespace as the first and second arguments to go straight there.
```shell
klo docker-desktop kube-system
```

For quickly switching contexts or namespaces provide 1 argument: the desired context or namespace (in the current-context).
```shell
klo docker-desktop

klo kube-system
```

To see where you are:
```shell
klo current

klo c
```

If a context or namespace is itself named `current` or `c`, use the two argument form to switch to it.

Both names are checked before anything is changed. A misspelled name, or the two arguments the wrong way round, is reported and your kubeconfig is left alone.
```shell
klo kube-system docker-desktop
context "kube-system" does not exist: did you mean klo docker-desktop kube-system?
```

## Installation

Download the latest release and source for linux and MacOS in the [GitHub releases](https://github.com/senoja/kube-locate/releases) or use the instructions below.  

### MacOS

Needs macOS 15 or later. Intel Macs need AVX2 (2013 or later).

#### Homebrew

```shell
brew tap senoja/formulas
brew trust --formula senoja/formulas/kube-locate
brew install kube-locate
```

#### curl

```shell
# Apple silicon
curl -L https://github.com/senoja/kube-locate/releases/download/v0.2.0/kube-locate-v0.2.0-aarch64-apple-darwin.tar.gz | tar xz -C /usr/local/bin

# Intel
curl -L https://github.com/senoja/kube-locate/releases/download/v0.2.0/kube-locate-v0.2.0-x86_64-apple-darwin.tar.gz | tar xz -C /usr/local/bin
```

### Linux

Needs AVX2 on x86_64, or Armv8.2 on arm64.

#### curl

```shell
# x86_64
curl -L https://github.com/senoja/kube-locate/releases/download/v0.2.0/kube-locate-v0.2.0-x86_64-unknown-linux-musl.tar.gz | tar xz -C /usr/local/bin

# arm64
curl -L https://github.com/senoja/kube-locate/releases/download/v0.2.0/kube-locate-v0.2.0-aarch64-unknown-linux-musl.tar.gz | tar xz -C /usr/local/bin
```

## Building

Needs Blood (the version pinned in `package.blood`) and Clang 16+.

```shell
make build   # build ./klo
make check   # tests, type check and lint
make release # tarballs for macOS and Linux in ./dist (Apple silicon Mac with Docker)
```

## Ideas

- there can be lag when retrieving the namespaces after selecting a context to switch to: it would be nice to poll for the namespaces on boot while the user selects the context and in some cases render faster
- type ahead filter in interactive mode
- fuzzy matching in normal mode
- allow user configuration:
  - highlight (invert and bold?)
  - interactive mode (arrow keys, vim jk, type ahead, etc.)
