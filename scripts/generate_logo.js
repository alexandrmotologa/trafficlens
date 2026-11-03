const fs = require('fs');
const path = require('path');
const { Resvg } = require(path.join(__dirname, '../web/node_modules/@resvg/resvg-js'));

function buildLogoSvg() {
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1024 1024" width="1024" height="1024">
  <defs>
    <clipPath id="squircle-clip">
      <rect x="24" y="24" width="976" height="976" rx="220" />
    </clipPath>

    <linearGradient id="cyan-glow" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#00f5ff"/>
      <stop offset="100%" stop-color="#0284c7"/>
    </linearGradient>

    <linearGradient id="amber-glow" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#fbbf24"/>
      <stop offset="100%" stop-color="#ea580c"/>
    </linearGradient>

    <filter id="subtle-shadow" x="-10%" y="-10%" width="120%" height="120%">
      <feDropShadow dx="0" dy="16" stdDeviation="20" flood-color="#000000" flood-opacity="0.14" />
    </filter>
  </defs>

  <!-- Luxury White Squircle Container -->
  <rect x="24" y="24" width="976" height="976" rx="220" fill="#ffffff" stroke="#e2e8f0" stroke-width="6" />

  <g clip-path="url(#squircle-clip)">
    <g transform="translate(512, 512)" filter="url(#subtle-shadow)">

      <!-- Hexagonal Architectural Gateway Frame -->
      <polygon points="
        0,-390
        338,-195
        338,195
        0,390
        -338,195
        -338,-195
      " fill="none" stroke="#0f172a" stroke-width="36" stroke-linejoin="round" />

      <polygon points="
        0,-355
        307,-177
        307,177
        0,355
        -307,177
        -307,-177
      " fill="none" stroke="#00f5ff" stroke-width="4" opacity="0.45" stroke-dasharray="16, 12" />

      <!-- Symmetrical Origami Mascot: The Optical Owl (Centered at 0,0) -->

      <!-- 100% Watertight Solid Base Silhouette -->
      <path d="
        M 0,-210
        L 150,-280
        L 180,-190
        L 220,-110
        L 270,-20
        L 310,120
        L 210,290
        L 100,320
        L 0,340
        L -100,320
        L -210,290
        L -310,120
        L -270,-20
        L -220,-110
        L -180,-190
        L -150,-280
        Z
      " fill="#0b0f19" />

      <!-- Plumicorns / Horned Ear Tufts -->
      <polygon points="0,-210 -150,-280 -80,-170" fill="#334155" />
      <polygon points="-150,-280 -180,-190 -80,-170" fill="#1e293b" />
      <polygon points="0,-210 150,-280 80,-170" fill="#1e293b" />
      <polygon points="150,-280 180,-190 80,-170" fill="#0f172a" />

      <!-- Forehead & Brow Ridge -->
      <polygon points="0,-210 -80,-170 0,-140" fill="#475569" />
      <polygon points="0,-210 80,-170 0,-140" fill="#1e293b" />
      <polygon points="0,-140 -80,-170 -150,-125 -35,-85" fill="#334155" />
      <polygon points="0,-140 80,-170 150,-125 35,-85" fill="#1e293b" />

      <!-- Outer Facial Disc -->
      <polygon points="-180,-190 -220,-110 -150,-95 -80,-170" fill="#334155" />
      <polygon points="180,-190 220,-110 150,-95 80,-170" fill="#1e293b" />
      <polygon points="-220,-110 -270,-20 -150,-95" fill="#1e293b" />
      <polygon points="220,-110 270,-20 150,-95" fill="#0f172a" />
      <polygon points="-270,-20 -180,-10 -150,-95" fill="#334155" />
      <polygon points="270,-20 180,-10 150,-95" fill="#1e293b" />

      <!-- Facial Disc Lower Perimeter -->
      <polygon points="-180,-10 -90,-60 -35,-85 0,-40 -70,25" fill="#475569" />
      <polygon points="180,-10 90,-60 35,-85 0,-40 70,25" fill="#1e293b" />

      <!-- Optical Lens Eye Apertures (MITM Decryption Lenses) -->
      <!-- Left Eye -->
      <polygon points="-150,-95 -90,-125 -35,-85 -90,-60" fill="#0f172a" stroke="#00f5ff" stroke-width="3.5" stroke-linejoin="round" />
      <path d="M -135,-92 Q -90,-118 -48,-88 Q -90,-68 -135,-92 Z" fill="url(#cyan-glow)" />
      <polygon points="-94,-108 -86,-108 -88,-72 -92,-72" fill="#0b0f19" />
      <circle cx="-78" cy="-98" r="3.5" fill="#ffffff" />

      <!-- Right Eye -->
      <polygon points="150,-95 90,-125 35,-85 90,-60" fill="#0b0f19" stroke="#00f5ff" stroke-width="3.5" stroke-linejoin="round" />
      <path d="M 135,-92 Q 90,-118 48,-88 Q 90,-68 135,-92 Z" fill="url(#cyan-glow)" />
      <polygon points="86,-108 94,-108 92,-72 88,-72" fill="#0b0f19" />
      <circle cx="102" cy="-98" r="3.5" fill="#ffffff" />

      <!-- Beak (Amber Contrast Accent) -->
      <polygon points="0,-75 -22,-40 0,0" fill="#fbbf24" />
      <polygon points="0,-75 22,-40 0,0" fill="#ea580c" />
      <polygon points="0,-75 -6,-40 0,0" fill="#fef08a" />

      <!-- Chin & Throat Plumage (Subtle Slate, No Buck Teeth) -->
      <polygon points="-70,25 0,0 0,55" fill="#64748b" />
      <polygon points="70,25 0,0 0,55" fill="#475569" />

      <!-- Chest & Body Armor Facets (Packet Flow Geometry) -->
      <polygon points="0,55 -90,95 0,165" fill="#334155" />
      <polygon points="0,55 90,95 0,165" fill="#1e293b" />
      <polygon points="0,165 -70,205 0,265" fill="#475569" />
      <polygon points="0,165 70,205 0,265" fill="#1e293b" />
      <polygon points="0,265 -50,300 0,340" fill="#334155" />
      <polygon points="0,265 50,300 0,340" fill="#0f172a" />

      <!-- Wings (Folded Aerodynamic Armor Blades) -->
      <!-- Left Wing -->
      <polygon points="-270,-20 -180,-10 -180,90 -290,60" fill="#1e293b" />
      <polygon points="-290,60 -310,120 -230,190 -180,90" fill="#334155" />
      <polygon points="-230,190 -210,290 -140,240 -180,90" fill="#1e293b" />
      <polygon points="-140,240 -210,290 -100,320 -70,205" fill="#0f172a" />
      <polygon points="-180,-10 -70,25 -90,95 -180,90" fill="#475569" />
      <polygon points="-90,95 0,165 -70,205 -180,90" fill="#1e293b" />

      <!-- Right Wing -->
      <polygon points="270,-20 180,-10 180,90 290,60" fill="#0f172a" />
      <polygon points="290,60 310,120 230,190 180,90" fill="#1e293b" />
      <polygon points="230,190 210,290 140,240 180,90" fill="#0b0f19" />
      <polygon points="140,240 210,290 100,320 70,205" fill="#0f172a" />
      <polygon points="180,-10 70,25 90,95 180,90" fill="#1e293b" />
      <polygon points="90,95 0,165 70,205 180,90" fill="#0f172a" />

      <!-- Wing Primaries Accent Telemetry Lines -->
      <line x1="-310" y1="120" x2="-210" y2="290" stroke="#00f5ff" stroke-width="3" stroke-linecap="round" opacity="0.75" />
      <line x1="310" y1="120" x2="210" y2="290" stroke="#00f5ff" stroke-width="3" stroke-linecap="round" opacity="0.75" />

      <!-- Core Sensor Nodes -->
      <circle cx="0" cy="165" r="4.5" fill="#00f5ff" />
      <circle cx="0" cy="265" r="3.5" fill="#00f5ff" />
      <line x1="0" y1="165" x2="0" y2="265" stroke="#00f5ff" stroke-width="2" stroke-dasharray="4, 4" opacity="0.6" />

    </g>
  </g>
</svg>`;
}

async function renderLogo() {
  const outputDir = path.join(__dirname, '../docs/images');
  if (!fs.existsSync(outputDir)) {
    fs.mkdirSync(outputDir, { recursive: true });
  }

  const svg = buildLogoSvg();
  const svgPath = path.join(outputDir, 'logo.svg');
  const pngPath = path.join(outputDir, 'logo.png');

  fs.writeFileSync(svgPath, svg, 'utf8');

  const resvg = new Resvg(svg, {
    fitTo: { mode: 'width', value: 1024 },
  });
  const pngData = resvg.render();
  const pngBuffer = pngData.asPng();

  fs.writeFileSync(pngPath, pngBuffer);
  console.log('✓ Successfully rendered logo.svg and logo.png at 1024x1024 in docs/images/');
}

renderLogo().catch(console.error);
