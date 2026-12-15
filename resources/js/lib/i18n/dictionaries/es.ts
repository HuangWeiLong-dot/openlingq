import type { Dictionary } from './en';

const es: Dictionary = {
    meta: {
        tagline: 'Lee lo que te gusta y aprende el idioma por el camino.',
        description: '{name} es una forma de código abierto de aprender idiomas con contenido real.',
    },
    preview: {
        title: 'Tu próxima lección',
        language: 'Español · una página que elegiste',
        knownWords: 'Palabras conocidas',
    },
    theme: {
        label: 'Tema de color',
        light: 'Tema claro',
        dark: 'Tema oscuro',
    },
    language: {
        label: 'Idioma',
        choose: 'Elige un idioma',
        current: 'Idioma actual: {name}',
    },
    auth: {
        continueWithGoogle: 'Continuar con Google',
        or: 'o',
        name: 'Nombre',
        namePlaceholder: 'Ada Lovelace',
        email: 'Correo electrónico',
        emailPlaceholder: 'tu@ejemplo.com',
        password: 'Contraseña',
    },
    login: {
        title: 'Hola de nuevo',
        newHere: '¿Eres nuevo?',
        createAccount: 'Crea una cuenta',
        remember: 'Mantener la sesión iniciada',
        submit: 'Iniciar sesión',
    },
    register: {
        title: 'Crea tu cuenta',
        haveAccount: '¿Ya tienes una?',
        signIn: 'Inicia sesión',
        passwordHint: 'Al menos 8 caracteres.',
        submit: 'Crear cuenta',
    },
    dashboard: {
        title: 'Panel',
        welcome: 'Hola, {name}',
        signedInAs: 'Sesión iniciada como {email}',
        signedInWithGoogle: 'Sesión iniciada como {email} con Google',
    },
    userMenu: {
        label: 'Menú de la cuenta',
        theme: 'Tema',
        language: 'Idioma',
        signOut: 'Cerrar sesión',
    },
    nav: {
        label: 'Principal',
        features: 'Funciones',
        roadmap: 'Hoja de ruta',
        pricing: 'Precios',
        github: 'GitHub',
        signIn: 'Iniciar sesión',
        getStarted: 'Empezar',
        dashboard: 'Panel',
        openMenu: 'Abrir el menú',
        closeMenu: 'Cerrar el menú',
    },
    home: {
        title: 'Aprende idiomas con lo que te gusta',
        hero: {
            badge: 'Código abierto',
            news: 'Recién empezamos: síguenos en Discord',
            title: 'Lee lo que te gusta.',
            titleAccent: 'Aprende el idioma.',
            description:
                'Importa libros, artículos y vídeos en el idioma que estás aprendiendo. Haz clic en las palabras que no conoces: {name} las recuerda todas, y cada página es más fácil que la anterior.',
            primary: 'Empezar',
            secondary: 'Estrella en GitHub',
            free: 'Gratis y de código abierto',
            export: 'Tus datos, siempre exportables',
        },
        reader: {
            window: 'Lector',
            library: 'Biblioteca',
            lessons: [
                { title: 'El trayecto de la mañana', kind: 'Artículo' },
                { title: 'Un cuento', kind: 'EPUB' },
                { title: 'Entrevista, parte 2', kind: 'Pódcast' },
            ],
            choose: 'Idioma de la demo',
            hint: 'Haz clic en una palabra',
            selected: 'Palabra elegida',
            none: 'Haz clic en una palabra del texto para verla aquí.',
            new: 'Nueva',
            learning: 'Aprendiendo',
            known: 'Conocida',
            status: '{word}, {status}',
            setStatus: 'Marcar como',
            lookup: 'Buscarla en el Wikcionario',
            knownWords: 'Palabras conocidas',
            coverage: 'De este texto entendido',
        },
        sentences:
            'La misma frase en trece idiomas. {name} está pensado para el que estás aprendiendo, incluidos los idiomas sin espacios.',
        stats: {
            selfHost: 'si lo alojas tú, para siempre',
            openSource: 'del código es abierto',
            interface: 'idiomas de interfaz, y más bienvenidos',
        },
        features: {
            eyebrow: 'Lo que hará',
            title: 'Un lector que sabe',
            titleAccent: 'qué palabras conoces.',
            description: 'Esto es lo que estamos construyendo primero. Síguelo, o ayúdanos a construirlo.',
            importTitle: 'Lee de todo',
            importBody:
                'Importa texto, libros EPUB enteros y artículos de la web. Cada uno se convierte en una lección.',
            importDrop: 'Suelta un EPUB, pega un enlace o un texto',
            importKinds: ['EPUB', 'Artículo web', 'Texto'],
            lookupTitle: 'Haz clic para aprender',
            lookupBody: 'Busca cualquier palabra y márcala como nueva, aprendiendo o conocida.',
            lemmaTitle: 'Palabras, no formas',
            lemmaBody: 'Las palabras se siguen por lema: «fue» cuenta como «ir». Las expresiones también.',
            listenTitle: 'Escucha mientras lees',
            listenBody: 'Vídeos de YouTube con subtítulos, pódcasts y audio sincronizado frase a frase.',
            languagesTitle: 'Cualquier idioma que leas',
            languagesBody: 'Con una separación de palabras adecuada para japonés, chino, coreano y tailandés.',
            reviewTitle: 'Repasos que se quedan',
            reviewBody: 'Repetición espaciada integrada para las palabras que aprendes, y exportación a Anki.',
            reviewAgain: 'Otra vez',
            reviewGood: 'Bien',
            reviewDue: '{count} para repasar hoy',
        },
        data: {
            eyebrow: 'Tus datos',
            title: 'Tus palabras son tuyas.',
            titleAccent: 'Llévatelas a donde quieras.',
            description:
                'Sin ataduras. Úsalo en tu propio equipo, exporta todo y deja que tu asistente de IA lea tu vocabulario.',
            planned: 'Previsto',
            steps: [
                { title: 'Alójalo tú', body: 'Un solo binario o una imagen Docker, en tu portátil o en tu servidor.' },
                { title: 'Exporta', body: 'Cada palabra, lección y repaso en CSV o JSON, cuando quieras.' },
                {
                    title: 'Conecta',
                    body: 'Un servidor MCP permite a Claude y a otros asistentes escribir lecciones a tu nivel.',
                },
            ],
        },
        roadmap: {
            eyebrow: 'Hoja de ruta',
            title: 'Hacia dónde vamos.',
            titleAccent: 'Nada de esto está hecho todavía.',
            description: 'Este es el plan, a la vista de todos. Cada punto se puede discutir en Discord y GitHub.',
            planned: 'Previsto',
            sections: [
                {
                    title: 'Lectura',
                    items: [
                        'Importar texto, libros EPUB y artículos de la web',
                        'Hacer clic en una palabra para buscarla y elegir su estado',
                        'Seguir las palabras por lema',
                        'Expresiones y frases hechas',
                        'Separación de palabras para japonés, chino, coreano y tailandés',
                    ],
                },
                {
                    title: 'Escucha',
                    items: [
                        'Importar vídeos de YouTube con subtítulos',
                        'Importar audio y pódcasts, y transcribirlos',
                        'Audio sincronizado frase a frase, con bucle y repetición',
                    ],
                },
                { title: 'Repaso', items: ['Repetición espaciada integrada', 'Exportación a Anki'] },
                {
                    title: 'Tus datos',
                    items: [
                        'Exportar todo en CSV o JSON',
                        'Alojarlo tú mismo con un solo binario o una imagen Docker',
                        'Una versión alojada para quien no quiera ocuparse de ello',
                    ],
                },
                {
                    title: 'Integraciones',
                    items: [
                        'Un servidor MCP, para que los asistentes de IA conviertan cualquier texto en una lección a tu nivel',
                    ],
                },
                {
                    title: 'En todas partes',
                    items: [
                        'Funciona bien en móviles y tabletas',
                        'Sincronización entre dispositivos',
                        'Lectura sin conexión',
                    ],
                },
            ],
        },
        pricing: {
            title: 'Gratis si lo alojas tú.',
            titleAccent: 'Para siempre.',
            description: '{name} es de código abierto bajo la licencia AGPL. Una versión alojada está en camino.',
            compare: 'Comparar los planes',
        },
    },
    pricing: {
        title: 'Precios',
        description: '{name} es gratis si lo alojas tú, para siempre.',
        intro: 'Gratis si lo alojas tú, para siempre. Una versión alojada está en camino, para quien prefiera no ocuparse de un servidor.',
        popular: 'Muy pronto',
        billing: { label: 'Facturación', monthly: 'Mensual', annually: 'Anual', save: 'Ahorra {percent}' },
        plans: {
            selfHosted: {
                name: 'Autoalojado',
                price: 'Gratis',
                period: 'para siempre',
                limits: [
                    { label: 'Servidor', value: 'El tuyo' },
                    { label: 'Actualizaciones', value: 'Cuando tú quieras' },
                    { label: 'Tus palabras', value: 'En tu equipo' },
                    { label: 'Licencia', value: 'AGPL-3.0' },
                ],
                featuresIntro: 'Todo, sin excepción',
                features: [
                    'Un solo binario o una imagen Docker',
                    'Exporta todo en CSV o JSON',
                    'Cambia el código, también es tuyo',
                ],
                cta: 'Ver en GitHub',
            },
            cloud: {
                name: 'Nube',
                monthly: 'al mes, facturado cada mes',
                annually: 'al año, facturado cada año',
                orAnnually: 'o {price} al año, facturado cada año',
                limits: [
                    { label: 'Servidor', value: 'El nuestro' },
                    { label: 'Actualizaciones', value: 'Automáticas' },
                    { label: 'Tus palabras', value: 'Exportables siempre' },
                    { label: 'Licencia', value: 'AGPL-3.0' },
                ],
                featuresIntro: 'Todo lo de Autoalojado, y además',
                features: [
                    'Nada que instalar',
                    'Copias de seguridad incluidas',
                    'Sincronización entre tus dispositivos',
                ],
                cta: 'Únete a la lista de espera en Discord',
            },
        },
        included: 'Todos los planes usan el mismo código abierto, y te dejan llevarte todos tus datos.',
        question: '¿Tienes otra cosa en mente?',
        askOnDiscord: 'Pregunta en Discord',
        faqTitle: 'Preguntas',
        faq: [
            {
                question: '¿Puedo usarlo hoy?',
                answer: 'Todavía no. {name} está en sus inicios y nada está listo para usar. Únete al Discord para seguir el proyecto, o para ayudar.',
            },
            {
                question: '¿Alojarlo yo mismo es realmente gratis?',
                answer: 'Sí. El código es AGPL-3.0: puedes usarlo, modificarlo y compartirlo. Ninguna función se reserva para usuarios de pago.',
            },
            {
                question: '¿Cuánto cuesta la versión en la nube?',
                answer: '{monthly} al mes, o {annually} al año con facturación anual. Alojarlo tú mismo seguirá siendo gratis en cualquier caso.',
            },
            {
                question: '¿En qué se diferencia de LingQ?',
                answer: 'La misma idea: aprender con contenido real y llevar la cuenta de las palabras que conoces. Pero {name} es de código abierto, puedes alojarlo tú mismo y llevarte todos tus datos.',
            },
            {
                question: '¿Qué idiomas admitirá?',
                answer: 'Cualquier idioma que puedas leer, con una separación de palabras adecuada para idiomas como el japonés, el chino, el coreano y el tailandés.',
            },
            {
                question: '¿Cómo puedo ayudar?',
                answer: 'Código, diseño, traducciones y comentarios: todo es bienvenido. Empieza en Discord o en GitHub.',
            },
        ],
    },
    cta: {
        title: 'Constrúyelo',
        titleAccent: 'con nosotros.',
        description:
            '{name} se hace a la vista de todos. Saluda en Discord, informa de un problema o envía una contribución.',
        discord: 'Únete al Discord',
        github: 'Ver el código',
    },
    footer: {
        tagline: 'Una alternativa de código abierto a LingQ.',
        product: 'Producto',
        community: 'Comunidad',
        discord: 'Discord',
        github: 'GitHub',
        license: 'Publicado bajo la licencia AGPL-3.0.',
    },
};

export default es;
