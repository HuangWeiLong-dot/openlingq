// Captures every web screen. Usage: node shoot.mjs <outdir>
import { chromium } from 'playwright';
const out = process.argv[2];
const B = 'http://localhost:8000';
const browser = await chromium.launch();
let n = 0;
const pad = () => String(++n).padStart(2, '0');

async function ctx(opts = {}) {
    const c = await browser.newContext({ viewport: { width: 1440, height: 900 }, deviceScaleFactor: 1, ...opts });
    await c.addInitScript(() => localStorage.setItem('openlingq:onboarding-folded', '1'));
    return c;
}
async function shot(page, name, { full = false, url } = {}) {
    if (url) await page.goto(B + url, { waitUntil: 'networkidle' });
    await page.waitForTimeout(1500);
    await page.screenshot({ path: `${out}/${pad()}-${name}.png`, fullPage: full });
    console.log('ok', n, name);
}
async function login(c) {
    const p = await c.newPage();
    await p.goto(B + '/login', { waitUntil: 'networkidle' });
    await p.fill('input[type=email]', 'test@example.com');
    await p.fill('input[type=password]', 'password');
    await Promise.all([p.waitForURL('**/dashboard'), p.press('input[type=password]', 'Enter')]);
    return p;
}

// Public pages, signed out.
{
    const c = await ctx();
    const p = await c.newPage();
    await shot(p, 'landing', { url: '/', full: true });
    await shot(p, 'pricing', { url: '/pricing', full: true });
    await shot(p, 'learn-languages', { url: '/learn', full: true });
    await shot(p, 'learn-japanese', { url: '/learn/japanese', full: true });
    await shot(p, 'landing-french', { url: '/fr' });
    await shot(p, 'docs', { url: '/docs' });
    await shot(p, 'docs-page', { url: '/docs/self-hosting/docker' });
    await p.keyboard.press('Meta+k'); await p.keyboard.press('Control+k');
    await p.waitForTimeout(400); await p.keyboard.type('docker');
    await shot(p, 'docs-search');
    await p.keyboard.press('Escape');
    await shot(p, 'login', { url: '/login' });
    await shot(p, 'register', { url: '/register' });
    await shot(p, 'not-found', { url: '/this-page-does-not-exist' });
    await c.close();
}

// The app, signed in.
async function app(suffix, opts) {
    const c = await ctx(opts);
    const p = await login(c);
    const s = (x) => x + suffix;
    await shot(p, s('dashboard'), { url: '/dashboard', full: true });
    await shot(p, s('library'), { url: '/lessons' });
    await p.goto(B + '/lessons/create', { waitUntil: 'networkidle' });
    for (const tab of await p.locator('[role=tab]').all()) {
        await tab.click();
        await shot(p, s('import-' + (await tab.innerText()).trim().toLowerCase().replace(/\W+/g, '-')));
    }
    await shot(p, s('reader'), { url: '/lessons/19' });
    await p.locator('[data-word]', { hasText: /^sierra$/ }).first().click();
    await p.waitForTimeout(2500);
    await shot(p, s('reader-word'));
    await p.keyboard.press('Escape');
    await p.locator('[data-word]', { hasText: /^mirador$/ }).first().click();
    await p.waitForTimeout(2500);
    await shot(p, s('reader-learning-word'));
    await shot(p, s('reader-youtube'), { url: '/lessons/3' });
    await shot(p, s('reader-article'), { url: '/lessons/2' });
    await shot(p, s('lesson-failed'), { url: '/lessons/7' });
    await shot(p, s('course'), { url: '/courses/1' });
    await p.goto(B + '/courses/1', { waitUntil: 'networkidle' });
    await p.locator('a[href^="/lessons/"]').nth(1).click();
    await p.waitForLoadState('networkidle');
    await shot(p, s('course-chapter'), { full: true });
    await shot(p, s('vocabulary'), { url: '/vocabulary' });
    await shot(p, s('vocabulary-known'), { url: '/vocabulary?status=known' });
    await shot(p, s('vocabulary-search'), { url: '/vocabulary?search=zo' });
    await shot(p, s('review'), { url: '/review' });
    await p.keyboard.press('Space');
    await shot(p, s('review-revealed'));
    await shot(p, s('settings-export'), { url: '/settings/export' });
    await shot(p, s('settings-tokens'), { url: '/settings/tokens' });
    await shot(p, s('settings-billing'), { url: '/settings/billing' });
    await p.goto(B + '/dashboard', { waitUntil: 'networkidle' });
    await p.locator('[data-sidebar=footer] button, [data-slot=sidebar-footer] button').first().click().catch(() => {});
    await shot(p, s('user-menu'));
    await c.close();
}
await app('', {});
await app('-dark', { colorScheme: 'dark' });

// Phone size.
{
    const c = await ctx({ viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, isMobile: true, hasTouch: true });
    const p = await login(c);
    await shot(p, 'mobile-dashboard', { url: '/dashboard' });
    await shot(p, 'mobile-reader', { url: '/lessons/19' });
    await p.locator('[data-word]', { hasText: /^sierra$/ }).first().tap();
    await p.waitForTimeout(2500);
    await shot(p, 'mobile-reader-word');
    await shot(p, 'mobile-vocabulary', { url: '/vocabulary' });
    await shot(p, 'mobile-review', { url: '/review' });
    await c.close();
    const g = await ctx({ viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, isMobile: true, hasTouch: true });
    const q = await g.newPage();
    await shot(q, 'mobile-landing', { url: '/' });
    await g.close();
}
await browser.close();
