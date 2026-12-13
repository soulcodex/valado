"""Release verifier fixture paths, constants and captured tool payloads."""

from __future__ import annotations

import shutil
from pathlib import Path

ROOT = Path(__file__).resolve().parents[3]

VERIFY = Path(__file__).with_name("verify.py")

PUBLIC_KEY = ROOT / "release/public.asc"

REAL_GPG = shutil.which("gpg")

GO_LICENSE = "third_party/licenses/go/LICENSE"
GO_PATENTS = "third_party/licenses/go/PATENTS"
GO_TEXT_PATHS = (GO_LICENSE, GO_PATENTS)

SHA = "a" * 40

OTHER_SHA = "b" * 40

REPO = "soulcodex/valado"

TAG = "v0.1.0"

RELEASE_ID = 123

TARGETS = ("darwin_amd64", "darwin_arm64", "linux_amd64", "linux_arm64")

VALID_STATUS = (
    """\
[GNUPG:] NEWSIG
[GNUPG:] KEY_CONSIDERED 1FB33621EA1E320CB534E4EF0CDE73F1F87D01DB 0
[GNUPG:] GOODSIG A23DAFF82D91392D Valado Release Signing <info@soulcodex.es>
[GNUPG:] VALIDSIG F9CD055DC254F2154F47AF4FA23DAFF82D91392D 2026-11-26 1795734000 0 4 0 22 8 00"""
    """ 1FB33621EA1E320CB534E4EF0CDE73F1F87D01DB
[GNUPG:] TRUST_UNDEFINED 0 pgp
"""
)

GPG_KEY_LISTING = (
    """\
sec:-:255:22:0CDE73F1F87D01DB:1795613067:1858685067::-:::cSC:::::ed25519:::0:
fpr:::::::::1FB33621EA1E320CB534E4EF0CDE73F1F87D01DB:
uid:-::::1795613067::8FA0C421E89C2BC126EA9472581746376D5277F9::"""
    """Valado Release Signing <info@soulcodex.es>::::::::::0:
ssb:-:255:22:A23DAFF82D91392D:1795613233:1858685233:::::s:::::ed25519::
fpr:::::::::F9CD055DC254F2154F47AF4FA23DAFF82D91392D:
"""
)

GPG_KEY_LISTING_WITHOUT_SUBKEY = """\
sec:-:255:22:0CDE73F1F87D01DB:1795613067:1858685067::-:::cSC:::::ed25519:::0:
fpr:::::::::1FB33621EA1E320CB534E4EF0CDE73F1F87D01DB:
"""

PUBLIC_KEY_CHECK = (
    "tru::1:1797037356:0:3:1:5\n"
    "pub:-:255:22:0CDE73F1F87D01DB:1795613067:1858685067::-:::cSC:::::ed25519:::0:\n"
    "fpr:::::::::1FB33621EA1E320CB534E4EF0CDE73F1F87D01DB:\n"
    "uid:-::::1795613067::8FA0C421E89C2BC126EA9472581746376D5277F9::Valado Release Si"
    "gning <info@soulcodex.es>::::::::::0:\n"
    "sig:!::22:0CDE73F1F87D01DB:1795613067::::Valado Release Signing <info@soulcodex."
    "es>:13x::1FB33621EA1E320CB534E4EF0CDE73F1F87D01DB:::10:\n"
    "sub:-:255:22:A23DAFF82D91392D:1795613233:1858685233:::::s:::::ed25519::\n"
    "fpr:::::::::F9CD055DC254F2154F47AF4FA23DAFF82D91392D:\n"
    "sig:!::22:0CDE73F1F87D01DB:1795613233::::Valado Release Signing <info@soulcodex."
    "es>:18x::1FB33621EA1E320CB534E4EF0CDE73F1F87D01DB:::10:\n"
)

FAKE_GPG = """\
#!/usr/bin/env python3
import os
import sys

args = sys.argv[1:]
if "--verify" in args:
    status = os.environ.get("FAKE_GPG_STATUS")
    if status is None:
        sys.exit(2)
    with open(status, encoding="utf-8") as fixture:
        sys.stdout.write(fixture.read())
    sys.exit(int(os.environ.get("FAKE_GPG_EXIT", "0")))
if "--list-secret-keys" in args and os.environ.get("FAKE_GPG_SECRET"):
    with open(os.environ["FAKE_GPG_SECRET"], encoding="utf-8") as fixture:
        sys.stdout.write(fixture.read())
    sys.exit(0)
real = os.environ["REAL_GPG"]
os.execv(real, [real, *args])
"""

FAKE_GH = """\
#!/usr/bin/env python3
import json
import os
import sys

args = sys.argv[1:]
if not args or args[0] != "api":
    sys.exit(2)
path = args[-1]
log = os.environ.get("FAKE_GH_LOG")
if log:
    with open(log, "a", encoding="utf-8") as output:
        output.write(" ".join(args) + "\\n")
with open(os.environ["FAKE_GH_RESPONSES"], encoding="utf-8") as source:
    responses = json.load(source)
if path not in responses:
    sys.exit(1)
print(json.dumps(responses[path]))
"""
