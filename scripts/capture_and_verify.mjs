#!/usr/bin/env node
/**
 * Universal Multi-Viewport UI Capture & DOM Telemetry Scanner
 * Enhanced with forensic UI/UX audit probes:
 * - Reads agent-kit.config.json
 * - Supports authenticated protected-route JWT seeding via REST login endpoint
 * - Pinpoints top overflowing DOM culprit elements (tag, className, right, width)
 * - Probes mobile viewports (<= 430px) for iOS Safari auto-zoom inputs (font-size < 16px)
 * - Generates in-place CAPTURE_MANIFEST.md with clickable file:/// IDE links
 * - Prevents redundant rescans when git HEAD is unchanged (via scan-state.json; override with --force)
 */
import fs from 'node:fs';
import path from 'node:path';
import { execSync } from 'node:child_process';
import { createRequire } from 'node:module';

async function loadPlaywright(configDir) {
  const req = createRequire(import.meta.url);
  const candidatePaths = [
    process.cwd(),
    configDir,
    ...(process.env.NODE_PATH ? process.env.NODE_PATH.split(path.delimiter) : []),
  ].filter(Boolean);

  // Also check immediate child directories of configDir (e.g., monorepo web/frontend subdirs)
  if (configDir && fs.existsSync(configDir)) {
    try {
      for (const entry of fs.readdirSync(configDir, { withFileTypes: true })) {
        if (entry.isDirectory() && !entry.name.startsWith('.') && entry.name !== 'node_modules') {
          const subNodeModules = path.join(configDir, entry.name, 'node_modules');
          if (fs.existsSync(subNodeModules)) {
            candidatePaths.push(subNodeModules);
          }
        }
      }
    } catch {
      // ignore unreadable dirs
    }
  }

  for (const base of candidatePaths) {
    try {
      const resolved = req.resolve('playwright', { paths: [base] });
      return req(resolved);
    } catch {
      // continue searching
    }
  }
  return await import('playwright');
}

function getGitHead(cwd) {
  try {
    return execSync('git rev-parse --short HEAD', { cwd, stdio: ['ignore', 'pipe', 'ignore'] })
      .toString()
      .trim();
  } catch {
    return 'nogit';
  }
}

async function fetchAuthSession(authCfg) {
  if (!authCfg || !authCfg.enabled || !authCfg.loginEndpoint) return null;
  try {
    const res = await fetch(authCfg.loginEndpoint, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(authCfg.credentials || {}),
    });
    if (!res.ok) {
      console.warn(`[WARN] Auth login failed (${res.status}) at ${authCfg.loginEndpoint}`);
      return null;
    }
    const data = await res.json();
    const token = data?.[authCfg.tokenJsonPath || 'token'] || data?.data?.token || null;
    const user = data?.[authCfg.userJsonPath || 'user'] || data?.data?.user || null;
    return token ? { token, user } : null;
  } catch (err) {
    console.warn(`[WARN] Auth login request error: ${err.message}`);
    return null;
  }
}

function generateMarkdownManifest(captureDir, manifestData) {
  const manifestMdPath = path.join(captureDir, 'CAPTURE_MANIFEST.md');
  const entries = Object.values(manifestData);
  const totalOverflow = entries.filter((e) => e.overflow > 0).length;
  const lines = [
    '# Automated Multi-Viewport UI Capture & DOM Telemetry Manifest',
    '',
    `- **Generated At:** \`${new Date().toISOString()}\``,
    `- **Total Captures Tracked:** **${entries.length}**`,
    `- **Strict 0px Overflow Gate:** ${totalOverflow === 0 ? '✅ **100% PASSED (0 violations)**' : `⚠️ **${totalOverflow} captures exceed 0px**`}`,
    '',
    '| Route | Viewport | Theme | Overflow X | iOS Zoom Risks | Console Errs | Screenshot (Click to Open in IDE) |',
    '| :--- | :---: | :---: | :---: | :---: | :---: | :--- |',
  ];

  for (const item of entries) {
    const ovfBadge = item.overflow === 0 ? '`0px` ✅' : `\`+${item.overflow}px\` 🔴`;
    const zoomBadge = (item.iosZoomInputs || 0) === 0 ? '`0` ✅' : `\`${item.iosZoomInputs}\` ⚠️`;
    const errBadge = (item.consoleErrorCount || 0) === 0 ? '`0` ✅' : `\`${item.consoleErrorCount}\` ⚠️`;
    const link = item.screenshotPath
      ? `[${path.basename(item.screenshotPath)}](file://${item.screenshotPath})`
      : '*(no-screenshot)*';
    lines.push(
      `| \`${item.route}\` | \`${item.viewport}\` | \`${item.theme}\` | ${ovfBadge} | ${zoomBadge} | ${errBadge} | ${link} |`
    );
  }

  fs.mkdirSync(captureDir, { recursive: true });
  fs.writeFileSync(manifestMdPath, lines.join('\n') + '\n');
}

async function main() {
  const args = process.argv.slice(2);
  const getArg = (flag, fallback = null) => {
    const eqFound = args.find((a) => a.startsWith(`${flag}=`));
    if (eqFound) return eqFound.slice(flag.length + 1);
    const idx = args.indexOf(flag);
    if (idx !== -1 && idx + 1 < args.length && !args[idx + 1].startsWith('--')) {
      return args[idx + 1];
    }
    return fallback;
  };
  const hasFlag = (flag) => args.includes(flag);

  const configPath = path.resolve(getArg('--config', 'agent-kit.config.json'));
  if (!fs.existsSync(configPath)) {
    console.error(`Config not found: ${configPath}`);
    process.exit(1);
  }
  const cfg = JSON.parse(fs.readFileSync(configPath, 'utf8'));
  const targetRoute = getArg('--route', null);
  const saveScreenshots = hasFlag('--screenshots');
  const forceScan = hasFlag('--force');
  const probes = cfg.ergonomicsProbes || {
    reportOverflowCulprits: true,
    checkIosAutoZoomInputs: true,
    checkHeaderChromeBudget: true,
    maxHeaderChromePx: 180,
    generateMarkdownManifest: true,
  };
  const maxHeaderChromePx = Number(probes.maxHeaderChromePx || 180);

  const configDir = path.dirname(configPath);
  const scanStatePath = path.resolve(configDir, cfg.scanStateFile || 'audit-captures/scan-state.json');
  const headSha = getGitHead(configDir);
  let prevState = {};
  if (fs.existsSync(scanStatePath)) {
    try {
      prevState = JSON.parse(fs.readFileSync(scanStatePath, 'utf8'));
    } catch {
      prevState = {};
    }
  }

  const skipUnchanged = Boolean(cfg.antiLoop?.skipUnchangedCommit === true);
  if (skipUnchanged && !forceScan && !targetRoute && prevState.lastCleanCommit === headSha && headSha !== 'nogit') {
    console.log(JSON.stringify({ skipped: true, reason: 'UnchangedSinceLastCleanScan', headSha }));
    return;
  }

  const routes = targetRoute ? [targetRoute] : cfg.routes || ['/'];
  const publicRoutes = new Set(cfg.publicRoutes || ['/login', '/register', '/forgot-password', '/reset-password']);
  const viewports = cfg.viewports || [
    { name: 'mobile', width: 390, height: 844 },
    { name: 'tablet', width: 768, height: 1024 },
    { name: 'laptop', width: 1024, height: 768 },
    { name: 'web', width: 1440, height: 900 },
  ];
  const themes = cfg.themes || ['light', 'dark'];
  const baseUrl = (cfg.appUrl || 'http://localhost:3000').replace(/\/+$/, '');
  const captureDir = path.resolve(configDir, cfg.captureDir || 'audit-captures/latest');
  const manifestJsonPath = path.join(captureDir, 'manifest_data.json');

  let manifestData = {};
  if (fs.existsSync(manifestJsonPath)) {
    try {
      manifestData = JSON.parse(fs.readFileSync(manifestJsonPath, 'utf8'));
    } catch {
      manifestData = {};
    }
  }

  const authSession = await fetchAuthSession(cfg.auth);

  const { chromium } = await loadPlaywright(configDir);
  const browser = await chromium.launch();
  const page = await browser.newPage();

  const consoleErrors = [];
  const failedRequests = [];
  page.on('pageerror', (err) => consoleErrors.push(err.message));
  page.on('response', (res) => {
    if (res.status() >= 400) failedRequests.push(`${res.status()} ${res.url()}`);
  });

  // Prime origin for localStorage manipulation if auth is configured
  if (authSession) {
    await page.goto(baseUrl, { waitUntil: 'domcontentloaded', timeout: 20000 }).catch(() => {});
  }

  const issues = [];
  const ergonomicsWarnings = [];

  for (const vp of viewports) {
    await page.setViewportSize({ width: vp.width, height: vp.height });
    for (const route of routes) {
      const isPublic = publicRoutes.has(route);
      for (const theme of themes) {
        const errsBefore = consoleErrors.length;

        if (authSession) {
          await page.evaluate(
            ({ session, isPub, authCfg }) => {
              const keys = authCfg?.localStorageKeys || ['token', 'auth_token'];
              const userKey = authCfg?.userStorageKey || 'user';
              if (isPub) {
                keys.forEach((k) => localStorage.removeItem(k));
                localStorage.removeItem(userKey);
              } else {
                keys.forEach((k) => localStorage.setItem(k, session.token));
                if (session.user) localStorage.setItem(userKey, JSON.stringify(session.user));
              }
            },
            { session: authSession, isPub: isPublic, authCfg: cfg.auth }
          );
        }

        await page.goto(`${baseUrl}${route}`, { waitUntil: 'domcontentloaded', timeout: 20000 });
        await page.evaluate((t) => {
          document.documentElement.classList.toggle('dark', t === 'dark');
          localStorage.setItem('theme', t);
        }, theme);
        await page.waitForLoadState('networkidle', { timeout: 4000 }).catch(() => {});
        await page.waitForTimeout(250);

        const telemetry = await page.evaluate(
          ({ checkCulprits, checkIosZoom, checkHeaderChrome, maxChromePx, vpWidth, isPub }) => {
            const overflow = Math.max(0, document.documentElement.scrollWidth - window.innerWidth);
            const culprits = [];
            if (overflow > 0 && checkCulprits) {
              for (const el of document.querySelectorAll('*')) {
                const r = el.getBoundingClientRect();
                if (r.right > window.innerWidth + 0.5) {
                  culprits.push({
                    tag: el.tagName,
                    className: (el.className || '').toString().slice(0, 90),
                    right: Math.round(r.right),
                    width: Math.round(r.width),
                  });
                }
              }
            }

            const iosZoomInputs = [];
            if (checkIosZoom && vpWidth <= 430) {
              for (const input of document.querySelectorAll('input, textarea, select')) {
                const style = window.getComputedStyle(input);
                if (style.display === 'none' || style.visibility === 'hidden') continue;
                const fontSize = parseFloat(style.fontSize || '16');
                if (fontSize < 16) {
                  iosZoomInputs.push({
                    tag: input.tagName,
                    placeholder: input.getAttribute('placeholder') || input.getAttribute('name') || '',
                    fontSize: `${fontSize}px`,
                  });
                }
              }
            }

            let headerChromePx = 0;
            let duplicatePageHeading = false;
            if (checkHeaderChrome && !isPub && vpWidth >= 1024) {
              const headerEl = document.querySelector('header');
              const headerBottom = headerEl ? Math.round(headerEl.getBoundingClientRect().bottom) : 0;
              const mainEl = document.querySelector('main');
              const firstSection = mainEl ? mainEl.firstElementChild : null;
              const firstRect = firstSection ? firstSection.getBoundingClientRect() : null;
              // If first child inside main looks like a compact toolbar / control strip (< 140px tall) above metrics, include its bottom
              if (firstRect && firstRect.height < 140) {
                headerChromePx = Math.round(firstRect.bottom);
              } else {
                headerChromePx = headerBottom;
              }
              const headings = Array.from(document.querySelectorAll('main h1, main h2'))
                .slice(0, 3)
                .map((h) => h.textContent?.trim().toLowerCase())
                .filter(Boolean);
              if (headings.length >= 2 && headings[0] === headings[1]) {
                duplicatePageHeading = true;
              }
              if (headerChromePx > maxChromePx || duplicatePageHeading) {
                return {
                  overflow,
                  topCulprits: culprits.slice(0, 3),
                  iosZoomInputs,
                  headerChromePx,
                  duplicatePageHeading,
                };
              }
            }

            return {
              overflow,
              topCulprits: culprits.slice(0, 3),
              iosZoomInputs,
              headerChromePx,
              duplicatePageHeading,
            };
          },
          {
            checkCulprits: probes.reportOverflowCulprits !== false,
            checkIosZoom: probes.checkIosAutoZoomInputs !== false,
            checkHeaderChrome: probes.checkHeaderChromeBudget !== false,
            maxChromePx: maxHeaderChromePx,
            vpWidth: vp.width,
            isPub: isPublic,
          }
        );

        if (telemetry.overflow > 0) {
          issues.push({
            viewport: `${vp.name}(${vp.width})`,
            route,
            theme,
            overflow: telemetry.overflow,
            topCulprits: telemetry.topCulprits,
          });
        }

        if (telemetry.iosZoomInputs.length > 0) {
          ergonomicsWarnings.push({
            viewport: `${vp.name}(${vp.width})`,
            route,
            theme,
            type: 'IOS_AUTO_ZOOM_INPUT_LT_16PX',
            inputs: telemetry.iosZoomInputs.slice(0, 3),
          });
        }

        if (probes.checkHeaderChromeBudget !== false && !isPublic && vp.width >= 1024) {
          if (telemetry.headerChromePx > maxHeaderChromePx || telemetry.duplicatePageHeading) {
            ergonomicsWarnings.push({
              viewport: `${vp.name}(${vp.width})`,
              route,
              theme,
              type: telemetry.duplicatePageHeading ? 'DUPLICATE_PAGE_BANNER_HEADING' : 'HEADER_CHROME_BLOATED',
              headerChromePx: telemetry.headerChromePx,
              maxHeaderChromePx,
            });
          }
        }

        let screenshotPath = null;
        if (saveScreenshots) {
          const slug = route.replace(/[^a-zA-Z0-9]+/g, '_').replace(/^_|_$/g, '') || 'home';
          const outDir = path.join(captureDir, slug, vp.name);
          fs.mkdirSync(outDir, { recursive: true });
          screenshotPath = path.join(outDir, `${theme}.png`);
          await page.screenshot({ path: screenshotPath, fullPage: true });
        }

        const key = `${route}__${vp.name}__${theme}`;
        manifestData[key] = {
          route,
          viewport: `${vp.name}(${vp.width}x${vp.height})`,
          theme,
          overflow: telemetry.overflow,
          topCulprits: telemetry.topCulprits,
          iosZoomInputs: telemetry.iosZoomInputs.length,
          consoleErrorCount: consoleErrors.length - errsBefore,
          screenshotPath,
          updatedAt: new Date().toISOString(),
        };
      }
    }
  }

  await browser.close();

  fs.mkdirSync(captureDir, { recursive: true });
  fs.writeFileSync(manifestJsonPath, JSON.stringify(manifestData, null, 2));
  if (probes.generateMarkdownManifest !== false) {
    generateMarkdownManifest(captureDir, manifestData);
  }

  fs.mkdirSync(path.dirname(scanStatePath), { recursive: true });
  fs.writeFileSync(
    scanStatePath,
    JSON.stringify(
      {
        lastScannedAt: new Date().toISOString(),
        lastScannedCommit: headSha,
        lastCleanCommit: issues.length === 0 && consoleErrors.length === 0 ? headSha : prevState.lastCleanCommit || null,
        issuesCount: issues.length,
        ergonomicsWarningsCount: ergonomicsWarnings.length,
      },
      null,
      2
    )
  );

  console.log(
    JSON.stringify(
      {
        headSha,
        routesScanned: routes.length,
        authenticated: Boolean(authSession),
        issues,
        ergonomicsWarnings,
        consoleErrors,
        failedRequests,
      },
      null,
      2
    )
  );
  if (issues.length > 0 || consoleErrors.length > 0) {
    process.exitCode = 1;
  }
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
