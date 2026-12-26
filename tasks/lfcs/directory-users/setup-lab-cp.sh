#!/bin/bash
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get install -yq sssd-ldap libnss-sss libpam-sss sssd-tools ldap-utils

curl -fsS --retry 5 --retry-connrefused http://lab-w1:8000/shop-ldap.crt -o /etc/ssl/certs/shop-ldap.crt
cat > /usr/local/sbin/lab-login <<'EOF'
#!/usr/bin/env python3
"""lab-login user password: opens a session as a login does, and says if it worked."""
import ctypes as c, sys
pam = c.CDLL('libpam.so.0'); libc = c.CDLL('libc.so.6')
libc.calloc.restype = c.c_void_p; libc.strdup.restype = c.c_void_p; libc.strdup.argtypes = [c.c_char_p]
class Response(c.Structure): _fields_ = [('text', c.c_void_p), ('code', c.c_int)]
Talk = c.CFUNCTYPE(c.c_int, c.c_int, c.c_void_p, c.POINTER(c.POINTER(Response)), c.c_void_p)
def talk(n, messages, answer, data):
    r = c.cast(libc.calloc(n, c.sizeof(Response)), c.POINTER(Response))
    for i in range(n): r[i].text = libc.strdup(sys.argv[2].encode())
    answer[0] = r
    return 0
class Conv(c.Structure): _fields_ = [('talk', Talk), ('data', c.c_void_p)]
conv, h = Conv(Talk(talk), None), c.c_void_p()
code = pam.pam_start(b'login', sys.argv[1].encode(), c.byref(conv), c.byref(h))
for step in ('pam_authenticate', 'pam_acct_mgmt', 'pam_open_session'):
    code = code or getattr(pam, step)(h, 0)
pam.pam_close_session(h, 0); pam.pam_end(h, code)
sys.exit(1 if code else 0)
EOF
chmod +x /usr/local/sbin/lab-login
