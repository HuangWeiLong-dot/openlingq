import { HugeiconsIcon, type HugeiconsProps } from '@hugeicons/react';
import {
    AlertCircleIcon as AlertCircleGlyph,
    ArrowRightIcon as ArrowRightGlyph,
    BookIcon as BookGlyph,
    BookOpenTextIcon as BookOpenTextGlyph,
    BotIcon as BotGlyph,
    CheckCheckIcon as CheckCheckGlyph,
    CheckIcon as CheckGlyph,
    ChevronDownIcon as ChevronDownGlyph,
    ChevronLeftIcon as ChevronLeftGlyph,
    ChevronRightIcon as ChevronRightGlyph,
    CircleCheckIcon as CircleCheckGlyph,
    CloudOffIcon as CloudOffGlyph,
    CopyIcon as CopyGlyph,
    Delete02Icon as Delete02Glyph,
    DownloadIcon as DownloadGlyph,
    ExternalLinkIcon as ExternalLinkGlyph,
    FileScriptIcon as FileScriptGlyph,
    FileSpreadsheetIcon as FileSpreadsheetGlyph,
    FileTextIcon as FileTextGlyph,
    HeadphonesIcon as HeadphonesGlyph,
    HouseIcon as HouseGlyph,
    LayersIcon as LayersGlyph,
    LibraryIcon as LibraryGlyph,
    LogOutIcon as LogOutGlyph,
    NewspaperIcon as NewspaperGlyph,
    PartyPopperIcon as PartyPopperGlyph,
    PauseIcon as PauseGlyph,
    PlayIcon as PlayGlyph,
    PlusIcon as PlusGlyph,
    RepeatIcon as RepeatGlyph,
    RepeatOne01Icon as RepeatOne01Glyph,
    RotateCcwIcon as RotateCcwGlyph,
    SearchIcon as SearchGlyph,
    SkipBackIcon as SkipBackGlyph,
    SkipForwardIcon as SkipForwardGlyph,
    TriangleAlertIcon as TriangleAlertGlyph,
    UnfoldMoreIcon as UnfoldMoreGlyph,
    VolumeHighIcon as VolumeHighGlyph,
    YoutubeIcon as YoutubeGlyph,
    Key01Icon as Key01Glyph,
    Wallet01Icon as Wallet01Glyph,
    SparklesIcon as SparklesGlyph,
    CreditCardIcon as CreditCardGlyph,
    DashboardSquare01Icon as DashboardSquare01Glyph,
    ShieldUserIcon as ShieldUserGlyph,
    PickaxeIcon as PickaxeGlyph,
    UserGroupIcon as UserGroupGlyph,
    LockPasswordIcon as LockPasswordGlyph,
    FireIcon as FireGlyph,
    SnowIcon as SnowGlyph,
    Target02Icon as Target02Glyph,
    Mic01Icon as Mic01Glyph,
    Cancel01Icon as Cancel01Glyph,
    Award01Icon as Award01Glyph,
    Route01Icon as Route01Glyph,
    SquareLock02Icon as SquareLock02Glyph,
} from '@hugeicons/core-free-icons';

type IconProps = Omit<HugeiconsProps, 'icon'>;

/** Hugeicons glyphs as named components, so pages read like `<PlayIcon />`. */
function make(icon: NonNullable<HugeiconsProps['icon']>) {
    return function Icon(props: IconProps) {
        return <HugeiconsIcon icon={icon} aria-hidden="true" {...props} />;
    };
}

export const AlertCircleIcon = make(AlertCircleGlyph);
export const ArrowRightIcon = make(ArrowRightGlyph);
export const BookIcon = make(BookGlyph);
export const BookOpenTextIcon = make(BookOpenTextGlyph);
export const BotIcon = make(BotGlyph);
export const CheckCheckIcon = make(CheckCheckGlyph);
export const CheckIcon = make(CheckGlyph);
export const ChevronDownIcon = make(ChevronDownGlyph);
export const ChevronLeftIcon = make(ChevronLeftGlyph);
export const ChevronRightIcon = make(ChevronRightGlyph);
export const ChevronsUpDownIcon = make(UnfoldMoreGlyph);
export const CircleCheckIcon = make(CircleCheckGlyph);
export const CloudOffIcon = make(CloudOffGlyph);
export const CopyIcon = make(CopyGlyph);
export const DownloadIcon = make(DownloadGlyph);
export const ExternalLinkIcon = make(ExternalLinkGlyph);
export const FileJsonIcon = make(FileScriptGlyph);
export const FileSpreadsheetIcon = make(FileSpreadsheetGlyph);
export const FileTextIcon = make(FileTextGlyph);
export const HeadphonesIcon = make(HeadphonesGlyph);
export const HouseIcon = make(HouseGlyph);
export const LayersIcon = make(LayersGlyph);
export const LibraryIcon = make(LibraryGlyph);
export const LogOutIcon = make(LogOutGlyph);
export const NewspaperIcon = make(NewspaperGlyph);
export const PartyPopperIcon = make(PartyPopperGlyph);
export const PauseIcon = make(PauseGlyph);
export const PlayIcon = make(PlayGlyph);
export const PlusIcon = make(PlusGlyph);
export const Repeat1Icon = make(RepeatOne01Glyph);
export const RepeatIcon = make(RepeatGlyph);
export const RotateCcwIcon = make(RotateCcwGlyph);
export const SearchIcon = make(SearchGlyph);
export const SkipBackIcon = make(SkipBackGlyph);
export const SkipForwardIcon = make(SkipForwardGlyph);
export const Trash2Icon = make(Delete02Glyph);
export const TriangleAlertIcon = make(TriangleAlertGlyph);
export const Volume2Icon = make(VolumeHighGlyph);
export const YoutubeIcon = make(YoutubeGlyph);
export const KeyIcon = make(Key01Glyph);
export const WalletIcon = make(Wallet01Glyph);
export const SparklesIcon = make(SparklesGlyph);
export const CreditCardIcon = make(CreditCardGlyph);

export const DashboardSquareIcon = make(DashboardSquare01Glyph);
export const ShieldUserIcon = make(ShieldUserGlyph);
export const UsersIcon = make(UserGroupGlyph);
export const PickaxeIcon = make(PickaxeGlyph);
export const LockIcon = make(LockPasswordGlyph);
export const FlameIcon = make(FireGlyph);
export const SnowflakeIcon = make(SnowGlyph);
export const TargetIcon = make(Target02Glyph);
export const MicIcon = make(Mic01Glyph);
export const XIcon = make(Cancel01Glyph);
export const AwardIcon = make(Award01Glyph);
export const RouteIcon = make(Route01Glyph);
export const LockedIcon = make(SquareLock02Glyph);
