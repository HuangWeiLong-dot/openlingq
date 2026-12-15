/**
 * The hover underline from Aceternity UI's signup form: a cyan line and a
 * blurred indigo glow along a button's bottom edge. Put it inside an element
 * with the `group/btn relative` classes.
 */
export function BottomGradient() {
    return (
        <>
            <span className="absolute inset-x-0 -bottom-px block h-px w-full bg-linear-to-r from-transparent via-cyan-500 to-transparent opacity-0 transition duration-500 group-hover/btn:opacity-100" />
            <span className="absolute inset-x-10 -bottom-px mx-auto block h-px w-1/2 bg-linear-to-r from-transparent via-indigo-500 to-transparent opacity-0 blur-sm transition duration-500 group-hover/btn:opacity-100" />
        </>
    );
}
