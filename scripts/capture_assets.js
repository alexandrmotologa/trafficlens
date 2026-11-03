const fs = require('fs');
const path = require('path');
const { spawn } = require('child_process');
const puppeteer = require(path.join(__dirname, '../web/node_modules/puppeteer-core'));

const CHROME_PATH = fs.existsSync('C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe')
  ? 'C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe'
  : 'C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe';

const OUT_DIR = path.join(__dirname, '../docs/images');
const FRAMES_DIR = path.join(__dirname, '../docs/images/frames');

if (!fs.existsSync(OUT_DIR)) fs.mkdirSync(OUT_DIR, { recursive: true });
if (!fs.existsSync(FRAMES_DIR)) fs.mkdirSync(FRAMES_DIR, { recursive: true });

async function sleep(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

async function waitForServer(url, timeoutMs = 15000) {
  const start = Date.now();
  while (Date.now() - start < timeoutMs) {
    try {
      const res = await fetch(url);
      if (res.ok) return true;
    } catch (e) {
      // wait
    }
    await sleep(200);
  }
  throw new Error(`Timeout waiting for ${url}`);
}

async function run() {
  console.log('1. Starting TrafficLens standalone binary...');
  const binPath = path.join(__dirname, '../trafficlens.exe');
  const server = spawn(binPath, ['start', '--port', '9090', '--web-port', '9091'], {
    stdio: 'ignore',
    detached: false,
  });

  server.on('error', (err) => {
    console.error('Failed to start trafficlens.exe:', err);
    process.exit(1);
  });

  try {
    await waitForServer('http://127.0.0.1:9091/api/v1/status');
    console.log('✓ TrafficLens API and Web Studio are live on :9091');

    // 2. Create mock local file for Map Local demo
    const mockConfigPath = path.join(__dirname, 'mock_config.json');
    fs.writeFileSync(
      mockConfigPath,
      JSON.stringify(
        {
          environment: 'production',
          version: '3.4.12',
          features: {
            beta_checkout: true,
            high_throughput_pipeline: true,
            circuit_breaker_enabled: true,
          },
          telemetry: {
            sampling_rate: 0.1,
            endpoint: 'https://telemetry.internal.net/v1',
          },
        },
        null,
        2
      )
    );

    // 3. Configure Rules via REST API
    console.log('2. Configuring rules via API...');
    const rules = [
      {
        id: 'rule-stripe-charge',
        name: 'Mock Stripe Payment Intent',
        enabled: true,
        match: {
          urlPattern: '*://api.stripe.com/v1/charges',
          method: 'POST',
        },
        action: {
          overrideStatus: 200,
          overrideBody: JSON.stringify({
            id: 'ch_3N4x7kLkdI2jka9128',
            object: 'charge',
            amount: 4999,
            currency: 'usd',
            customer: 'cus_Q9xkP1a09z',
            status: 'succeeded',
            paid: true,
            captured: true,
            payment_method_details: {
              type: 'card',
              card: {
                brand: 'visa',
                last4: '4242',
                exp_month: 12,
                exp_year: 2028,
                funding: 'credit',
              },
            },
            receipt_url: 'https://pay.stripe.com/receipts/acct_1032D9203/ch_3N4x7kLkdI2jka9128',
          }),
          setHeaders: {
            'Content-Type': 'application/json',
            'X-Mock-Engine': 'TrafficLens',
          },
          delayMs: 35,
        },
      },
      {
        id: 'rule-auth0-token',
        name: 'Mock Auth0 Bearer & JWT Claims',
        enabled: true,
        match: {
          urlPattern: '*://auth.internal.dev/oauth/token',
          method: 'POST',
        },
        action: {
          overrideStatus: 200,
          overrideBody: JSON.stringify({
            access_token:
              'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJ1c3JfOTk4MjczNjQiLCJuYW1lIjoiQWxleCBNb3RvbG9nYSIsInJvbGUiOiJhZG1pbiIsImlzcyI6ImF1dGgudHJhZmZpY2xlbnMuZGV2IiwiaWF0IjoxNzk4OTkwMDAwLCJleHAiOjE4OTk5OTAwMDB9.dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk',
            token_type: 'Bearer',
            expires_in: 86400,
            scope: 'read:users write:gateway audit:logs',
          }),
          setHeaders: {
            'Content-Type': 'application/json',
          },
        },
      },
      {
        id: 'rule-checkout-500',
        name: 'Simulate Checkout 500 Outage',
        enabled: true,
        match: {
          urlPattern: '*://api.staging.internal/v2/checkout',
          method: 'POST',
        },
        action: {
          overrideStatus: 500,
          overrideBody: JSON.stringify({
            error: 'Internal Server Error',
            code: 'PAYMENT_GATEWAY_TIMEOUT',
            incident_id: 'inc_89842a8b9f',
            retryable: true,
          }),
          setHeaders: {
            'Content-Type': 'application/json',
            'X-Incident-Trace': 'tl-fault-injection',
          },
        },
      },
      {
        id: 'rule-map-local-config',
        name: 'Map Local Remote Config',
        enabled: true,
        match: {
          urlPattern: '*://cdn.example.org/app-config.json',
          method: 'GET',
        },
        action: {
          mapLocalPath: mockConfigPath,
        },
      },
    ];

    for (const rule of rules) {
      await fetch('http://127.0.0.1:9091/api/v1/rules', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(rule),
      });
    }

    // 4. Generate Traffic Through Proxy (:9090)
    console.log('3. Injecting authentic traffic through proxy...');
    const http = require('http');

    const makeProxiedRequest = (options, postData = null) => {
      return new Promise((resolve) => {
        const req = http.request(
          {
            host: '127.0.0.1',
            port: 9090,
            method: options.method || 'GET',
            path: options.url,
            headers: options.headers || {},
          },
          (res) => {
            let data = '';
            res.on('data', (c) => (data += c));
            res.on('end', () => resolve({ status: res.statusCode, body: data }));
          }
        );
        req.on('error', () => resolve({ status: 0 }));
        if (postData) req.write(postData);
        req.end();
      });
    };

    const jwtToken =
      'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJ1c3JfOTk4MjczNjQiLCJuYW1lIjoiQWxleCBNb3RvbG9nYSIsInJvbGUiOiJhZG1pbiIsImlzcyI6ImF1dGgudHJhZmZpY2xlbnMuZGV2IiwiaWF0IjoxNzk4OTkwMDAwLCJleHAiOjE4OTk5OTAwMDB9.dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk';

    // Send a realistic batch of sessions
    await makeProxiedRequest(
      {
        url: 'http://auth.internal.dev/oauth/token',
        method: 'POST',
        headers: {
          'Host': 'auth.internal.dev',
          'Content-Type': 'application/json',
          'User-Agent': 'MobileApp/2.4 (iOS 18.2; iPhone16,2)',
        },
      },
      JSON.stringify({ grant_type: 'client_credentials', client_id: 'ios_mobile_app' })
    );

    await makeProxiedRequest(
      {
        url: 'http://api.stripe.com/v1/charges',
        method: 'POST',
        headers: {
          'Host': 'api.stripe.com',
          'Authorization': `Bearer ${jwtToken}`,
          'Content-Type': 'application/json',
          'User-Agent': 'CheckoutService/1.0',
        },
      },
      JSON.stringify({ amount: 4999, currency: 'usd', customer: 'cus_Q9xkP1a09z' })
    );

    await makeProxiedRequest({
      url: 'http://cdn.example.org/app-config.json',
      method: 'GET',
      headers: {
        'Host': 'cdn.example.org',
        'Accept': 'application/json',
      },
    });

    await makeProxiedRequest(
      {
        url: 'http://api.staging.internal/v2/checkout',
        method: 'POST',
        headers: {
          'Host': 'api.staging.internal',
          'Content-Type': 'application/json',
          'X-Correlation-Id': 'corr_771928341',
        },
      },
      JSON.stringify({ cart_id: 'cart_091823', shipping_address: '100 Main St, SF' })
    );

    await makeProxiedRequest({
      url: 'http://api.github.com/users/alexandrmotologa/repos?per_page=10&sort=pushed',
      method: 'GET',
      headers: {
        'Host': 'api.github.com',
        'Accept': 'application/vnd.github.v3+json',
        'User-Agent': 'TrafficLens-Audit/1.0',
      },
    });

    await makeProxiedRequest(
      {
        url: 'http://grpc.payments.internal/v1.Billing/ProcessInvoice',
        method: 'POST',
        headers: {
          'Host': 'grpc.payments.internal',
          'Content-Type': 'application/grpc-web+proto',
          'X-Grpc-Web': '1',
        },
      },
      '\x00\x00\x00\x00\x1a\n\x0eINV-2026-9901\x12\x08USD 4999'
    );

    await makeProxiedRequest({
      url: 'http://stream.events.org/v1/tail?channel=orders',
      method: 'GET',
      headers: {
        'Host': 'stream.events.org',
        'Accept': 'text/event-stream',
      },
    });

    await makeProxiedRequest(
      {
        url: 'http://analytics.telemetry.io/v1/batch',
        method: 'POST',
        headers: {
          'Host': 'analytics.telemetry.io',
          'Content-Type': 'application/json',
          'X-Client-Version': '1.0.4',
        },
      },
      JSON.stringify({ events: [{ event: 'page_view', path: '/dashboard' }] })
    );

    await sleep(800);
    console.log('✓ Injected 8 diverse requests');

    // 5. Puppeteer Browser Automation
    console.log('4. Launching Chrome for screenshot capture...');
    const browser = await puppeteer.launch({
      executablePath: CHROME_PATH,
      headless: true,
      args: ['--no-sandbox', '--disable-setuid-sandbox', '--window-size=1600,1000'],
      defaultViewport: { width: 1500, height: 920, deviceScaleFactor: 2 },
    });

    const page = await browser.newPage();
    await page.goto('http://127.0.0.1:9091', { waitUntil: 'networkidle0' });
    await sleep(1000);

    // Frame capture helper for GIF
    let frameIdx = 0;
    const captureFrame = async () => {
      const framePath = path.join(FRAMES_DIR, `frame_${String(frameIdx++).padStart(3, '0')}.png`);
      await page.screenshot({ path: framePath });
    };

    // Capture initial frames
    for (let i = 0; i < 4; i++) {
      await captureFrame();
      await sleep(100);
    }

    // Click on Stripe session (specifically find tr containing 'api.stripe.com')
    await page.evaluate(() => {
      const trs = Array.from(document.querySelectorAll('tbody tr'));
      const stripeTr = trs.find((tr) => tr.innerText.includes('api.stripe.com'));
      if (stripeTr) stripeTr.click();
    });
    await sleep(700);

    // Capture desktop dashboard screenshot with Stripe JSON response payload
    const dashboardPath = path.join(OUT_DIR, 'trafficlens_dashboard.png');
    await page.screenshot({ path: dashboardPath });
    console.log('✓ Captured trafficlens_dashboard.png (with formatted Stripe JSON payload)');

    for (let i = 0; i < 6; i++) {
      await captureFrame();
      await sleep(100);
    }

    // Switch tab to JWT Token
    await page.evaluate(() => {
      const buttons = Array.from(document.querySelectorAll('button'));
      const jwtBtn = buttons.find((b) => b.innerText.trim() === 'JWT');
      if (jwtBtn) jwtBtn.click();
    });
    await sleep(700);

    const jwtPath = path.join(OUT_DIR, 'trafficlens_jwt_inspector.png');
    await page.screenshot({ path: jwtPath });
    console.log('✓ Captured trafficlens_jwt_inspector.png (with decoded claims & expiration)');

    for (let i = 0; i < 6; i++) {
      await captureFrame();
      await sleep(100);
    }

    // Switch back to payload tab
    await page.evaluate(() => {
      const buttons = Array.from(document.querySelectorAll('button'));
      const payloadBtn = buttons.find((b) => b.innerText.includes('Response Body'));
      if (payloadBtn) payloadBtn.click();
    });
    await sleep(300);

    // Select Stripe session and Checkout 500 session for Diff
    await page.evaluate(() => {
      const trs = Array.from(document.querySelectorAll('tbody tr'));
      const stripeTr = trs.find((tr) => tr.innerText.includes('api.stripe.com'));
      const checkoutTr = trs.find((tr) => tr.innerText.includes('api.staging.internal'));
      if (stripeTr) {
        const cb = stripeTr.querySelector('input[type="checkbox"]');
        if (cb) cb.click();
      }
      if (checkoutTr) {
        const cb = checkoutTr.querySelector('input[type="checkbox"]');
        if (cb) cb.click();
      }
    });
    await sleep(300);

    // Open Diff modal
    await page.evaluate(() => {
      const buttons = Array.from(document.querySelectorAll('button'));
      const diffBtn = buttons.find((b) => b.innerText.includes('Diff'));
      if (diffBtn) diffBtn.click();
    });
    await sleep(700);

    const diffPath = path.join(OUT_DIR, 'trafficlens_diff.png');
    await page.screenshot({ path: diffPath });
    console.log('✓ Captured trafficlens_diff.png (comparing 200 OK vs 500 Error)');

    for (let i = 0; i < 6; i++) {
      await captureFrame();
      await sleep(100);
    }

    // Close diff modal with Esc
    await page.keyboard.press('Escape');
    await sleep(400);

    // Open Rules Modal
    const rulesBtn = await page.$('button ::-p-text(Rules)');
    if (rulesBtn) {
      await rulesBtn.click();
      await sleep(600);

      const rulesPath = path.join(OUT_DIR, 'trafficlens_rules.png');
      await page.screenshot({ path: rulesPath });
      console.log('✓ Captured trafficlens_rules.png');

      for (let i = 0; i < 6; i++) {
        await captureFrame();
        await sleep(100);
      }

      await page.keyboard.press('Escape');
      await sleep(400);
    }

    // Capture Mobile Responsive Screenshot
    await page.setViewport({ width: 390, height: 844, deviceScaleFactor: 2, isMobile: true });
    await sleep(800);
    const mobilePath = path.join(OUT_DIR, 'trafficlens_mobile.png');
    await page.screenshot({ path: mobilePath });
    console.log('✓ Captured trafficlens_mobile.png (Mobile View)');

    await browser.close();

    // 6. Generate Animated GIF using ffmpeg
    console.log('5. Generating animated demo GIF with ffmpeg...');
    const { execSync } = require('child_process');
    const gifPath = path.join(OUT_DIR, 'trafficlens_demo.gif');
    const palettePath = path.join(FRAMES_DIR, 'palette.png');

    execSync(
      `ffmpeg -y -framerate 6 -i "${FRAMES_DIR}/frame_%03d.png" -vf "fps=10,scale=960:-1:flags=lanczos,palettegen" "${palettePath}"`,
      { stdio: 'inherit' }
    );
    execSync(
      `ffmpeg -y -framerate 6 -i "${FRAMES_DIR}/frame_%03d.png" -i "${palettePath}" -lavfi "fps=10,scale=960:-1:flags=lanczos [x]; [x][1:v] paletteuse=dither=bayer:bayer_scale=3" "${gifPath}"`,
      { stdio: 'inherit' }
    );

    console.log('✓ Successfully created trafficlens_demo.gif');

    // Clean up frames directory
    fs.rmSync(FRAMES_DIR, { recursive: true, force: true });
    if (fs.existsSync(mockConfigPath)) fs.unlinkSync(mockConfigPath);
  } finally {
    server.kill();
    console.log('✓ TrafficLens stopped');
  }
}

run().catch((err) => {
  console.error(err);
  process.exit(1);
});
