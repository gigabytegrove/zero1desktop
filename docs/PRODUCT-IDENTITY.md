# Zero1Desktop product identity

Zero1Desktop is an independent application for managing supported NAS products. It currently targets Zero1Local; Zero1NAS support will be implemented only when its actual API contract is available. Preserve the approved NAS-derived design and original 01 mark. The visible desktop wordmark must be Zero1Desktop, not Zero1Local. Do not change the theme or layout.

The application name is Zero1Desktop. Existing beta releases, updater asset names, Go module import paths, OS application identifiers, credential-vault service identifiers and settings directories retain their historical names for compatibility until a tested migration is available. Changing these blindly would strand existing installations or break updates. The current repository is zero1local-desktop; do not rename it without a tested updater migration. Manual beta.11 release packages are branded Zero1Desktop; a byte-identical legacy Debian asset and the historical machine-updater names maintain compatibility with installed clients.

Use the original NAS UI for complete management, with isolated native WebView sessions and no privileged bridge exposed to NAS-origin pages. Until isolation is proven on each platform, retain the existing external-browser management fallback. Do not claim embedded management is finished.

Target Zero1Local 1.5.5 compatibility, with independent desktop versioning. Native build, checksum-verified packages, real Windows/Linux mounts and update/reconnect tests remain required.
