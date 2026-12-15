/**
 * English: the source dictionary. Every other language is typed against it
 * (Dictionary), so a key missing in fr.ts or es.ts fails the typecheck.
 * {name} placeholders are filled by format(); Plural forms by plural().
 * Messages the server writes (validation errors) live in i18n/messages.go.
 */
const en = {
    meta: {
        tagline: 'Read what you love, and pick up the language along the way.',
        description: '{name} is an open source way to learn languages from real content.',
    },
    preview: {
        title: 'Your next lesson',
        language: 'Spanish · a page you chose',
        knownWords: 'Known words',
    },
    theme: {
        label: 'Color theme',
        light: 'Light theme',
        dark: 'Dark theme',
    },
    language: {
        label: 'Language',
        choose: 'Choose a language',
        current: 'Current language: {name}',
    },
    auth: {
        continueWithGoogle: 'Continue with Google',
        or: 'or',
        name: 'Name',
        namePlaceholder: 'Ada Lovelace',
        email: 'Email',
        emailPlaceholder: 'you@example.com',
        password: 'Password',
    },
    login: {
        title: 'Welcome back',
        newHere: 'New here?',
        createAccount: 'Create an account',
        remember: 'Keep me signed in',
        submit: 'Sign in',
    },
    register: {
        title: 'Create your account',
        haveAccount: 'Already have one?',
        signIn: 'Sign in',
        passwordHint: 'At least 8 characters.',
        submit: 'Create account',
    },
    dashboard: {
        title: 'Dashboard',
        welcome: 'Welcome, {name}',
        signedInAs: 'Signed in as {email}',
        signedInWithGoogle: 'Signed in as {email} with Google',
    },
    userMenu: {
        label: 'Account menu',
        theme: 'Theme',
        language: 'Language',
        signOut: 'Sign out',
    },
    nav: {
        label: 'Main',
        features: 'Features',
        roadmap: 'Roadmap',
        pricing: 'Pricing',
        github: 'GitHub',
        signIn: 'Sign in',
        getStarted: 'Get started',
        dashboard: 'Dashboard',
        openMenu: 'Open menu',
        closeMenu: 'Close menu',
    },
    home: {
        title: 'Learn languages from things you love',
        hero: {
            badge: 'Open source',
            news: 'Early days: follow along on Discord',
            title: 'Read what you love.',
            titleAccent: 'Learn the language.',
            description:
                "Import books, articles and videos in the language you're learning. Click the words you don't know, and {name} keeps track of every one, so each page gets easier than the last.",
            primary: 'Get started',
            secondary: 'Star on GitHub',
            free: 'Free and open source',
            export: 'Your data, always exportable',
        },
        reader: {
            window: 'Reader',
            library: 'Library',
            lessons: [
                { title: 'Morning commute', kind: 'Article' },
                { title: 'A short story', kind: 'EPUB' },
                { title: 'Interview, part 2', kind: 'Podcast' },
            ],
            choose: 'Demo language',
            hint: 'Click a word',
            selected: 'Selected word',
            none: 'Click any word in the text to see it here.',
            new: 'New',
            learning: 'Learning',
            known: 'Known',
            status: '{word}, {status}',
            setStatus: 'Mark as',
            lookup: 'Look it up on Wiktionary',
            knownWords: 'Words known',
            coverage: 'Of this text understood',
        },
        sentences:
            "The same sentence in thirteen languages. {name} is built for the one you're learning, including languages without spaces.",
        stats: {
            selfHost: 'to self-host, forever',
            openSource: 'of the code is open source',
            interface: 'interface languages, more welcome',
        },
        features: {
            eyebrow: 'What it will do',
            title: 'A reader that knows',
            titleAccent: 'which words you know.',
            description: "This is what we're building first. Follow along, or help build it.",
            importTitle: 'Read anything',
            importBody: 'Import plain text, whole EPUB books and web articles. Each one becomes a lesson.',
            importDrop: 'Drop an EPUB, paste a link or some text',
            importKinds: ['EPUB', 'Web article', 'Text'],
            lookupTitle: 'Click to learn',
            lookupBody: 'Look up any word, then mark it as new, learning or known.',
            lemmaTitle: 'Words, not word forms',
            lemmaBody: 'Words are tracked by lemma, so "went" counts as "go". Phrases too.',
            listenTitle: 'Listen along',
            listenBody: 'YouTube videos with subtitles, podcasts, and audio synced sentence by sentence.',
            languagesTitle: 'Any language you read',
            languagesBody: 'With proper word splitting for Japanese, Chinese, Korean and Thai.',
            reviewTitle: 'Review that sticks',
            reviewBody: 'Built-in spaced repetition for the words you are learning, and export to Anki.',
            reviewAgain: 'Again',
            reviewGood: 'Good',
            reviewDue: '{count} due today',
        },
        data: {
            eyebrow: 'Your data',
            title: 'Your words are yours.',
            titleAccent: 'Take them anywhere.',
            description:
                'No lock-in. Run it on your own machine, export everything, and let your AI assistant read your vocabulary.',
            planned: 'Planned',
            steps: [
                { title: 'Self-host', body: 'One binary or a Docker image, on your laptop or your server.' },
                { title: 'Export', body: 'Every word, lesson and review as CSV or JSON, whenever you want.' },
                {
                    title: 'Connect',
                    body: 'An MCP server lets Claude and other assistants write lessons at your level.',
                },
            ],
        },
        roadmap: {
            eyebrow: 'Roadmap',
            title: "Where we're headed.",
            titleAccent: 'Nothing here is done yet.',
            description: 'This is the plan, in the open. Every item is up for discussion on Discord and GitHub.',
            planned: 'Planned',
            sections: [
                {
                    title: 'Reading',
                    items: [
                        'Import text, EPUB books and web articles',
                        'Click a word to look it up and set its status',
                        'Track words by lemma',
                        'Phrases and multi-word expressions',
                        'Word splitting for Japanese, Chinese, Korean and Thai',
                    ],
                },
                {
                    title: 'Listening',
                    items: [
                        'Import YouTube videos with subtitles',
                        'Import audio and podcasts, and transcribe them',
                        'Audio synced sentence by sentence, with loop and replay',
                    ],
                },
                { title: 'Review', items: ['Built-in spaced repetition', 'Anki export'] },
                {
                    title: 'Your data',
                    items: [
                        'Export everything as CSV or JSON',
                        'Self-host with a single binary or Docker image',
                        "A hosted version for people who don't want to self-host",
                    ],
                },
                {
                    title: 'Integrations',
                    items: ['An MCP server, so AI assistants can turn any text into a lesson at your level'],
                },
                {
                    title: 'Everywhere',
                    items: ['Works well on phones and tablets', 'Sync across devices', 'Offline reading'],
                },
            ],
        },
        pricing: {
            title: 'Free to self-host.',
            titleAccent: 'Forever.',
            description: '{name} is open source under the AGPL. A hosted version is on the way.',
            compare: 'Compare the plans',
        },
    },
    pricing: {
        title: 'Pricing',
        description: '{name} is free to self-host, forever.',
        intro: 'Free to self-host, forever. A hosted version is on the way, for people who would rather not run a server.',
        popular: 'Coming soon',
        billing: { label: 'Billing', monthly: 'Monthly', annually: 'Annually', save: 'Save {percent}' },
        plans: {
            selfHosted: {
                name: 'Self-hosted',
                price: 'Free',
                period: 'forever',
                limits: [
                    { label: 'Server', value: 'Yours' },
                    { label: 'Updates', value: 'When you choose' },
                    { label: 'Your words', value: 'On your machine' },
                    { label: 'License', value: 'AGPL-3.0' },
                ],
                featuresIntro: 'Everything, nothing held back',
                features: [
                    'A single binary or a Docker image',
                    'Export everything as CSV or JSON',
                    'Change the code, it is yours too',
                ],
                cta: 'View on GitHub',
            },
            cloud: {
                name: 'Cloud',
                monthly: 'per month, billed monthly',
                annually: 'per year, billed annually',
                orAnnually: 'or {price} a year, billed annually',
                limits: [
                    { label: 'Server', value: 'Ours' },
                    { label: 'Updates', value: 'Automatic' },
                    { label: 'Your words', value: 'Exportable any time' },
                    { label: 'License', value: 'AGPL-3.0' },
                ],
                featuresIntro: 'Everything in Self-hosted, plus',
                features: ['Nothing to install', 'Backups handled for you', 'Sync across your devices'],
                cta: 'Join the waitlist on Discord',
            },
        },
        included: 'Every plan runs the same open source code, and lets you take all your data with you.',
        question: 'Something else in mind?',
        askOnDiscord: 'Ask on Discord',
        faqTitle: 'Questions',
        faq: [
            {
                question: 'Can I use it today?',
                answer: 'Not yet. {name} is in its early days, and nothing is ready to use. Join the Discord to follow along, or to help.',
            },
            {
                question: 'Is self-hosting really free?',
                answer: 'Yes. The code is AGPL-3.0: you can run it, change it and share it. No feature is kept for paying users.',
            },
            {
                question: 'What does the cloud version cost?',
                answer: '{monthly} a month, or {annually} a year when billed annually. Self-hosting stays free either way.',
            },
            {
                question: 'How is it different from LingQ?',
                answer: 'Same idea: learn from real content and keep track of the words you know. But {name} is open source, you can host it yourself, and you can take all your data with you.',
            },
            {
                question: 'Which languages will it support?',
                answer: 'Any language you can read, with proper word splitting for languages like Japanese, Chinese, Korean and Thai.',
            },
            {
                question: 'How can I help?',
                answer: 'Code, design, translations and feedback are all welcome. Start on Discord or GitHub.',
            },
        ],
    },
    cta: {
        title: 'Come build it',
        titleAccent: 'with us.',
        description: '{name} is made in the open. Say hi on Discord, open an issue, or send a pull request.',
        discord: 'Join the Discord',
        github: 'View the code',
    },
    footer: {
        tagline: 'An open source alternative to LingQ.',
        product: 'Product',
        community: 'Community',
        discord: 'Discord',
        github: 'GitHub',
        license: 'Released under the AGPL-3.0 license.',
    },
};

export type Dictionary = typeof en;

export default en;
