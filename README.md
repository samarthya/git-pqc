# git-pqc

A tiny checker: for each host, connect over TLS and print the **key-exchange group** the connection used, and **who
issued the certificate**. It is the program from the post
[My antivirus answered for GitHub](https://samarthya.me/posts/my-antivirus-answered-for-github/) on samarthya.me.

The issuer column is the point. My first version printed only the group, and on my machine it said GitHub already used
the post-quantum hybrid `X25519MLKEM768`. It didn't: the antivirus on my machine was intercepting HTTPS and answering
for every site, so my test only ever saw the antivirus, never GitHub. Printing the issuer shows who you are really talking to.

## Run it

Go (1.25 or later, standard library only):

```bash
cd go
go run . github.com www.google.com
```

Python (3.15 or later, built with OpenSSL 3.2 or later, standard library only):

```bash
python python/check.py github.com www.google.com
```

From Linux on 5 December 2026, with no proxy in the way, the Python version printed:

```text
github.com       x25519  issuer: Sectigo Public Server Authentication CA DV E36
www.google.com   X25519MLKEM768  issuer: WE2
```

(Go spells the classic group `X25519`; Python prints OpenSSL's name, `x25519`.)

| Column | Meaning |
|---|---|
| host | The site you asked about |
| group | The key exchange the connection used. `X25519MLKEM768` is the hybrid post-quantum one; `X25519` is classic only |
| issuer | The certificate authority that signed the certificate you received. If it isn't the site's real CA, something in the middle answered |

## Before you trust the result

- **Check the issuer.** A proxy, antivirus or company network that inspects HTTPS presents its own certificate, and
  the group you see is the one *it* chose, not the server's.
- **Measure from two places**, for example your machine and a Linux VM or CI runner. If they disagree, find out why.
- **Force the question.** The checker reports what the connection ended up with. To ask whether a server accepts the
  hybrid at all, offer only that group:

  ```bash
  echo | openssl s_client -groups X25519MLKEM768 -connect github.com:443 -servername github.com
  ```

  In Python, `ctx.set_groups("X25519MLKEM768")` does the same. On some Linux systems Python offers only `X25519` by
  default because it follows the system OpenSSL settings.
- **Results change.** Servers add post-quantum support over time; write down the date and place of every measurement.

## Why the two versions agree with the antivirus

Go and Python on Windows both trust the Windows certificate store, and an intercepting antivirus adds its own root
there, so neither complains. The `openssl` command keeps its own list and is the one that notices. Details and
references are in the [post](https://samarthya.me/posts/my-antivirus-answered-for-github/).

## Related posts

- [The locks I use without noticing](https://samarthya.me/posts/quantum-safe-0-locks-i-use-every-day/): where this
  started
- [My cryptography cheat sheet](https://samarthya.me/posts/crypto-words-cheat-sheet/): every term used here

## Licence

[MIT](LICENSE)
