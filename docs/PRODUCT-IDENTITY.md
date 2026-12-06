# Zero1Desktop product identity

Zero1Desktop is an independent application for managing supported NAS products. It currently targets Zero1Local; Zero1NAS support will be implemented only when its actual API contract is available. Preserve the approved NAS-derived design and original 01 mark. The visible desktop wordmark must be Zero1Desktop, not Zero1Local. Do not change the theme or layout.

The application name is Zero1Desktop. The canonical repository is gigabytegrove/zero1desktop, renamed in place. From beta.12 all release assets and portable executables use the canonical product name. Older releases remain immutable. The Go module import path, internal Debian package ID, installed compatibility executable path, single-instance ID, settings directory and credential-vault identifiers remain unchanged to preserve existing installations. Upgrade beta.11 and earlier manually once after the repository rename.

Use the original NAS UI for complete management, with isolated native WebView sessions and no privileged bridge exposed to NAS-origin pages. Until isolation is proven on each platform, retain the existing external-browser management fallback. Do not claim embedded management is finished.

Target Zero1Local 1.5.5 compatibility, with independent desktop versioning. Native build, checksum-verified packages, real Windows/Linux mounts and update/reconnect tests remain required.
