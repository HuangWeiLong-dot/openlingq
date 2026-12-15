import { cn } from 'cn';
import { Classic } from 'loading-dev';

type SpinnerProps = Omit<React.ComponentProps<'span'>, 'color'> & {
    /** Width and height in pixels. */
    size?: number;
    /** Any CSS color; defaults to the text color. */
    color?: string;
    /** Read by screen readers. */
    label?: string;
};

/** The app's one loading spinner: loading.dev's "classic" (twelve fading bars). */
function Spinner({ size = 16, color, label = 'Loading', className, ...props }: SpinnerProps) {
    return (
        <span
            data-slot="spinner"
            role="status"
            aria-label={label}
            className={cn('inline-flex shrink-0 items-center justify-center', className)}
            {...props}
        >
            <Classic size={size} color={color} />
        </span>
    );
}

export { Spinner };
