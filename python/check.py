import socket
import ssl
import sys

ctx = ssl.create_default_context()
for host in sys.argv[1:]:
    try:
        with socket.create_connection((host, 443)) as raw, ctx.wrap_socket(raw, server_hostname=host) as tls:
            issuer = dict(field[0] for field in tls.getpeercert()["issuer"])
            print(f"{host:<16} {tls.group()}  issuer: {issuer.get('commonName')}")
    except (OSError, ssl.SSLError) as err:
        print(f"{host:<16} error: {err}")
