import {
    AiChat02Icon,
    Book02Icon,
    BookOpen01Icon,
    CodeIcon,
    Database01Icon,
    File01Icon,
    FileImportIcon,
    Globe02Icon,
    HeadphonesIcon,
    HelpCircleIcon,
    Key01Icon,
    KeyboardIcon,
    RepeatIcon,
    Rocket01Icon,
    Route01Icon,
    ServerStack01Icon,
    Settings01Icon,
    WifiOff01Icon,
    YoutubeIcon,
} from '@hugeicons/core-free-icons';
import { HugeiconsIcon, type IconSvgElement } from '@hugeicons/react';

/** The icons pages and folders may name (`icon:` in frontmatter and meta.json, `icon=` on a Card). */
const ICONS: Record<string, IconSvgElement> = {
    rocket: Rocket01Icon,
    book: Book02Icon,
    reading: BookOpen01Icon,
    import: FileImportIcon,
    headphones: HeadphonesIcon,
    review: RepeatIcon,
    courses: Route01Icon,
    database: Database01Icon,
    offline: WifiOff01Icon,
    bot: AiChat02Icon,
    server: ServerStack01Icon,
    code: CodeIcon,
    settings: Settings01Icon,
    help: HelpCircleIcon,
    globe: Globe02Icon,
    keyboard: KeyboardIcon,
    youtube: YoutubeIcon,
    file: File01Icon,
    key: Key01Icon,
};

export function DocsIcon({ name, className }: { name: string; className?: string }) {
    const icon = ICONS[name];

    return icon ? <HugeiconsIcon icon={icon} className={className} /> : null;
}
