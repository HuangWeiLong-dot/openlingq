// Captures every web screen. Usage: node web.mjs <outdir>
// OLQ_URL is the server (default http://localhost:8000). The guided course
// screens read the right answers from the server's database, so they need
// OLQ_DATABASE_URL (psql on the PATH) and the courses imported; OLQ_SHOTS=guided
// takes only those.
import { execFileSync } from 'node:child_process';
import { chromium } from 'playwright';
const out = process.argv[2];
const B = process.env.OLQ_URL ?? 'http://localhost:8000';
const only = process.env.OLQ_SHOTS;
const browser = await chromium.launch();
let n = 0;
const pad = () => String(++n).padStart(2, '0');

async function ctx(opts = {}) {
    const c = await browser.newContext({ viewport: { width: 1440, height: 900 }, deviceScaleFactor: 1, locale: 'en-US', ...opts });
    await c.addInitScript(() => localStorage.setItem('openlingq:onboarding-folded', '1'));
    // Headless Chromium has no voices, so pages would trust that some will come: give it
    // those of a usual desktop, so that a language without one (Latin) shows as it does there.
    await c.addInitScript(() => {
        const voices = ['en-US', 'es-ES', 'fr-FR', 'de-DE', 'it-IT', 'ru-RU', 'uk-UA', 'el-GR'].map((lang) => ({
            lang,
            name: lang,
            voiceURI: lang,
            localService: true,
            default: lang === 'en-US',
        }));
        if (window.speechSynthesis) window.speechSynthesis.getVoices = () => voices;
    });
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

// Guided courses, numbered after the other screens. They run first, so the
// dashboard shots below show the streak and the course in progress.
n = 65;
await guided();
n = 0;

// Public pages, signed out.
if (!only) {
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
    await p.waitForTimeout(5000);
    await shot(p, s('reader-word'));
    await p.keyboard.press('Escape');
    await p.locator('[data-word]', { hasText: /^mirador$/ }).first().click();
    await p.waitForTimeout(5000);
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
    await shot(p, s('vocabulary-search'), { url: '/vocabulary?search=ca' });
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
if (!only) {
    await app('', {});
    await app('-dark', { colorScheme: 'dark' });
}

// Phone size.
if (!only) {
    const c = await ctx({ viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, isMobile: true, hasTouch: true });
    const p = await login(c);
    await shot(p, 'mobile-dashboard', { url: '/dashboard' });
    await shot(p, 'mobile-reader', { url: '/lessons/19' });
    await p.locator('[data-word]', { hasText: /^sierra$/ }).first().tap();
    await p.waitForTimeout(5000);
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

// The right answers of exercises, by id, from the server's database.
function answerKeys(ids) {
    if (!process.env.OLQ_DATABASE_URL) throw new Error('OLQ_DATABASE_URL is needed for the guided course screens');
    const rows = execFileSync('psql', [process.env.OLQ_DATABASE_URL, '-tAc', `select id, data from guided_exercises where id in (${ids.join(',')})`])
        .toString()
        .trim()
        .split('\n');
    return new Map(rows.map((row) => [Number(row.slice(0, row.indexOf('|'))), JSON.parse(row.slice(row.indexOf('|') + 1))]));
}

// Starts the course's next lesson (or the lesson with that title), and returns
// the attempt the page was given.
async function startLesson(p, slug, title) {
    await p.goto(`${B}/guided/courses/${slug}`, { waitUntil: 'networkidle' });
    const button = title ? p.locator(`button[aria-label$=": ${title}"]`) : p.locator('button[aria-label^="Start: "], button[aria-label^="Commencer: "], button[aria-label^="Empezar: "]');
    await Promise.all([p.waitForURL('**/guided/attempts/*'), button.first().click()]);
    await p.reload({ waitUntil: 'networkidle' });
    const page = JSON.parse(await p.locator('script[data-page]').textContent());
    return page.props.attempt;
}

async function begin(p) {
    await p.locator('main button').filter({ hasText: /^(Begin|Commencer|Empezar)$/ }).click();
    await p.waitForTimeout(300);
}

function bare(s) {
    return s.toLowerCase().replace(/[¡!¿?.,;:«»"]/g, '').trim();
}

// Answers the exercise on screen: rightly, or with a wrong answer.
async function answer(p, view, key, wrong = false) {
    const form = p.locator('main form');
    const pick = (text) => form.locator('[role=radio]').filter({ has: p.locator(`text="${text}"`) }).first().click();
    const type = (text) => form.locator('input').first().fill(text);
    switch (view.type) {
        case 'choose':
            await (wrong ? pick(view.choices.find((c) => c !== key.answer)) : pick(key.answer));
            break;
        case 'translate':
            await type(wrong ? 'I am not sure' : key.answers[0]);
            break;
        case 'gap':
            await (view.choices ? pick(key.answers[0]) : type(key.answers[0]));
            break;
        case 'listen':
            await (view.mode === 'pick' ? pick(key.text) : type(key.text));
            break;
        case 'build':
            for (const word of key.answer.split(/\s+/)) {
                const tile = view.tiles.find((t) => bare(t) === bare(word));
                await form.locator(`button[aria-label="Add “${tile}”"]:enabled, button[aria-label="Ajouter « ${tile} »"]:enabled, button[aria-label="Añadir «${tile}»"]:enabled`).first().click();
            }
            break;
        case 'match':
            for (const [left, right] of view.pairs) {
                await form.locator('button').filter({ has: p.locator(`text="${left}"`) }).first().click();
                await form.locator('button').filter({ has: p.locator(`text="${right}"`) }).last().click();
            }
            return;
        case 'speak':
            await form.locator('button').filter({ hasText: /Can't speak now|Impossible de parler|Ahora no puedo hablar/ }).click();
            return;
    }
    await form.locator('button[type=submit]').click();
}

async function next(p) {
    await p.locator('main form button[type=submit]').filter({ hasText: /Continue|Continuer|Continuar/ }).click();
    await p.waitForTimeout(400);
}

// Plays a lesson to its results, taking each kind of exercise once; the first
// translation is answered wrong, so it comes back in the retry round.
async function playLesson(p, attempt, { shots = true, wrongOnce = true } = {}) {
    const keys = answerKeys(attempt.exercises.map((e) => e.id));
    const seen = new Set();
    const queue = [...attempt.exercises];
    let wrongDone = !wrongOnce;
    for (let i = 0; i < queue.length; i++) {
        const view = queue[i];
        const retry = i >= attempt.exercises.length;
        const kind = view.type === 'gap' && view.choices ? 'gap-choose' : view.type === 'listen' ? `listen-${view.mode}` : view.type;
        await p.locator('main form').waitFor();
        if (shots && retry && !seen.has('retry')) {
            seen.add('retry');
            await shot(p, 'guided-retry-round');
        } else if (shots && !retry && !seen.has(kind)) {
            await shot(p, `guided-${kind}`);
        }
        const wrong = !wrongDone && view.type === 'translate' && !retry;
        await answer(p, view, keys.get(view.id), wrong);
        await p.locator('main form button[type=submit]').filter({ hasText: /Continue|Continuer|Continuar/ }).waitFor();
        if (wrong) {
            wrongDone = true;
            queue.push(view);
            if (shots) await shot(p, 'guided-wrong');
        } else if (shots && !retry && !seen.has(kind) && (view.type === 'choose' || view.type === 'match')) {
            await shot(p, `guided-${kind}-checked`);
        }
        seen.add(kind);
        await next(p);
    }
    await p.locator('main').getByText(/Lesson complete|Leçon terminée|Lección completada/).waitFor({ timeout: 15000 });
}

async function guided() {
    const desktop = await ctx();
    const p = await login(desktop);
    await shot(p, 'guided-courses', { url: '/guided', full: true });
    await shot(p, 'guided-path', { url: '/guided/courses/es-en', full: true });
    let attempt = await startLesson(p, 'es-en');
    await shot(p, 'guided-intro');
    await begin(p);
    await playLesson(p, attempt);
    await shot(p, 'guided-results', { full: true });
    await shot(p, 'guided-streak-goal', { url: '/guided' });

    // A second lesson, for what the first one doesn't have.
    attempt = await startLesson(p, 'es-en');
    await begin(p);
    const seen = new Set(['choose', 'match', 'listen-pick', 'translate', 'gap-choose', 'build', 'speak']);
    const keys = answerKeys(attempt.exercises.map((e) => e.id));
    for (const view of attempt.exercises) {
        const kind = view.type === 'gap' && view.choices ? 'gap-choose' : view.type === 'listen' ? `listen-${view.mode}` : view.type;
        if (!seen.has(kind)) {
            seen.add(kind);
            await shot(p, `guided-${kind}`);
        }
        await answer(p, view, keys.get(view.id));
        await p.locator('main form button[type=submit]').filter({ hasText: /Continue/ }).waitFor();
        await next(p);
    }

    // Latin and Greek start with their sounds and their alphabet.
    for (const slug of ['la-en', 'el-en']) {
        const name = slug === 'la-en' ? 'latin' : 'greek';
        await shot(p, `guided-${name}-path`, { url: `/guided/courses/${slug}` });
        await startLesson(p, slug);
        await shot(p, `guided-${name}-intro`);
        await begin(p);
        await shot(p, `guided-${name}-exercise`);
    }
    await desktop.close();

    // Dark, French and phone.
    const variants = [
        ['dark', { colorScheme: 'dark' }],
        ['fr', { locale: 'fr-FR' }],
        ['mobile', { viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, isMobile: true, hasTouch: true }],
    ];
    for (const [suffix, opts] of variants) {
        const c = await ctx(opts);
        const q = await login(c);
        if (suffix === 'fr') await shot(q, 'guided-courses-fr', { url: '/guided' });
        await shot(q, `guided-path-${suffix}`, { url: '/guided/courses/es-en' });
        await startLesson(q, 'es-en');
        await begin(q);
        await shot(q, `guided-exercise-${suffix}`);
        await c.close();
    }
}
