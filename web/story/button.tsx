import type { ComponentPropsWithoutRef } from "react";
type Props = ComponentPropsWithoutRef<"button"> & { size: "touch" | "lg" };
export function Button({ size, ...props }: Props) {
  return <button type="button" className="story-control" data-size={size} {...props} />;
}
