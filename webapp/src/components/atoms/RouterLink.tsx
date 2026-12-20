import type { JSX } from "@solidjs/web";

// The Solid router intercepts clicks on plain anchors, so a router link is an
// <a href>; `to` is mapped to `href`.
type RouterLinkProps = {
  to: string;
  class?: string;
  ariaLabel?: string;
  onClick?: () => void;
  children?: JSX.Element;
};

export function RouterLink(props: RouterLinkProps) {
  return (
    <a href={props.to} class={props.class} aria-label={props.ariaLabel} onClick={props.onClick}>
      {props.children}
    </a>
  );
}
