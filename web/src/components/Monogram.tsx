import { cva, type VariantProps } from "class-variance-authority"
import { cn } from "cn"

const monogramVariants = cva(
    [
        "inline-flex shrink-0 items-center justify-center select-none",
        "font-serif font-bold tracking-tight leading-none [&>span]:translate-y-[0.08em]",
        "transition-colors",
        "bg-primary text-background",
    ]
)

export interface DefaultMonogramProps extends Omit<MonogramProps, "value" | "label"> { }

export function DefaultMonogram(props: DefaultMonogramProps) {
    const value = "JR"
    return Monogram({ ...props, value, label: `Monogram that spells: "${value}"` })
}

export interface MonogramProps extends VariantProps<typeof monogramVariants> {
    value: string
    label: string
    href?: string
    className?: string
    nudgeClassName?: string
}

export function Monogram({
    value,
    href,
    label = `Monogram that spells: '${value}'`,
    className,
    nudgeClassName,
}: MonogramProps) {
    const content = (
        <span className={cn("block leading-none text-2xl sm:text-4xl px-[0.25em] py-[0.5em] transition-[font-size]", nudgeClassName)}>
            {value}
        </span>
    )

    if (href) {
        return (
            <a
                href={href}
                aria-label={label}
                className={cn(monogramVariants(), className)}
            >
                {content}
            </a>
        )
    }

    return (
        <div
            role="img"
            aria-label={label}
            className={cn(monogramVariants(), className)}
        >
            {content}
        </div>
    )
}