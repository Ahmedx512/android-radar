#!/usr/bin/env bash
set -euo pipefail
mkdir -p fonts
curl -fsSL "https://fonts.gstatic.com/s/spacegrotesk/v16/V8mDoQDjQSkFtoMM3T6r8E7mPbF4Cw.woff2" -o fonts/space-grotesk-var.woff2 || true
curl -fsSL "https://fonts.gstatic.com/s/ibmplexsansarabic/v12/Qw3MZRtWPQCuHme67tEYUIx3Kh0PHR9N6YNe.woff2" -o fonts/ibm-plex-sans-arabic-var.woff2 || true
ls -lh fonts/
