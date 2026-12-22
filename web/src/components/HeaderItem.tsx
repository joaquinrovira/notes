import { Link } from "@inertiajs/react"
import { cn } from "cn"

export interface HeaderNavItemProps {
    href: string
    label: string
    active?: boolean
    className?: string
}

export function HeaderNavItem({
    href,
    label,
    active = false,
    className,
}: HeaderNavItemProps) {
    return (
        <Link
            href={href}
            aria-current={active ? "page" : undefined}
            className={cn(
                "group inline-flex shrink-0 items-center justify-center self-center py-1",
                "text-xs tracking-[0.2em] uppercase",
                "text-muted-foreground transition-colors duration-200",
                "hover:text-foreground focus-visible:text-foreground focus-visible:outline-none",
                active && "text-foreground",
                className
            )}
        >
            {/* Relative anchor lives strictly on the text box, independent of header/monogram height */}
            <span className="relative inline-grid place-items-center pb-1">
                <span
                    aria-hidden="true"
                    className="col-start-1 row-start-1 font-semibold opacity-0 select-none"
                >
                    {label}
                </span>
                <span
                    className={cn(
                        "col-start-1 row-start-1 transition-[font-weight] duration-150",
                        active ? "font-semibold" : "font-medium group-hover:font-semibold"
                    )}
                >
                    {label}
                </span>

                <span
                    aria-hidden="true"
                    className={cn(
                        "bg-primary absolute right-0 bottom-0 left-0 h-px origin-center transition-transform duration-300 ease-out",
                        active
                            ? "scale-x-100"
                            : "scale-x-0 group-hover:scale-x-100 group-focus-visible:scale-x-100"
                    )}
                />
            </span>
        </Link>
    )
}