import * as React from "react"

import { type InputChoice, toInputChoices } from "@/lib/input-choices"
import { cn } from "@/lib/utils"

/**
 * The panel's text field. With `choices` it also offers a native list of usual values; typing any other value works.
 * The list never replaces the caller's own `list`, and a password field gets none.
 */
function Input({
  className,
  type,
  choices,
  list,
  ...props
}: React.ComponentProps<"input"> & { choices?: readonly (string | InputChoice)[] }) {
  const id = React.useId()
  const options = type === "password" || list ? [] : toInputChoices(choices)
  const field = (
    <input
      type={type}
      list={options.length > 0 ? id : list}
      data-slot="input"
      className={cn(
        "h-8 w-full min-w-0 rounded-lg border border-input bg-transparent px-2.5 py-1 text-base transition-colors outline-none file:inline-flex file:h-6 file:border-0 file:bg-transparent file:text-sm file:font-medium file:text-foreground placeholder:text-muted-foreground focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:pointer-events-none disabled:cursor-not-allowed disabled:bg-input/50 disabled:opacity-50 aria-invalid:border-destructive aria-invalid:ring-3 aria-invalid:ring-destructive/20 md:text-sm dark:bg-input/30 dark:disabled:bg-input/80 dark:aria-invalid:border-destructive/50 dark:aria-invalid:ring-destructive/40",
        className
      )}
      {...props}
    />
  )
  if (options.length === 0) return field
  return (
    <>
      {field}
      <datalist id={id}>
        {options.map((option) => (
          <option key={option.value} value={option.value} label={option.label} />
        ))}
      </datalist>
    </>
  )
}

export { Input }
