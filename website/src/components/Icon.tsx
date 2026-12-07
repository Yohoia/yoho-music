import { createUniqueId } from 'solid-js'
import { kubaiIcons } from './icons-data'

const customPaths = {
  wave: '<path d="M2 12h2M6 8v8M10 5v14M14 8v8M18 10v4M22 12h-2"/>',
  notch: '<rect x="2" y="4" width="20" height="16" rx="3"/><path d="M9 4v1.5a1.5 1.5 0 0 0 1.5 1.5h3A1.5 1.5 0 0 0 15 5.5V4"/>',
}

export type IconName = keyof typeof kubaiIcons | keyof typeof customPaths

export function Icon(props: { name: IconName; size?: number; class?: string }) {
  const id = createUniqueId()
  const markup = () => {
    const name = props.name
    if (name === 'notch' || name === 'wave') {
      return `<g fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">${customPaths[name]}</g>`
    }

    // These documents are build-time imports. Scope mask IDs to each icon instance.
    const svg = kubaiIcons[name]
    return svg.slice(svg.indexOf('>') + 1, svg.lastIndexOf('</svg>'))
      .replace(/id="|url\(#/g, prefix => `${prefix}kubai-${id}-`)
  }

  return (
    <svg
      class={props.class}
      width={props.size ?? 18}
      height={props.size ?? 18}
      viewBox="0 0 24 24"
      aria-hidden="true"
      innerHTML={markup()}
    />
  )
}

export function Transport(props: { name: 'play' | 'pause' | 'prev' | 'next'; size?: number }) {
  return <Icon name={props.name} size={props.size} />
}

export function GitHubMark(props: { size?: number }) {
  return (
    <svg width={props.size ?? 18} height={props.size ?? 18} viewBox="0 0 24 24" aria-hidden="true">
      <path
        fill="currentColor"
        d="M12 .5a11.5 11.5 0 0 0-3.6 22.4c.6.1.8-.3.8-.6v-2c-3.2.7-3.9-1.5-3.9-1.5-.5-1.3-1.3-1.7-1.3-1.7-1-.7.1-.7.1-.7 1.2.1 1.8 1.2 1.8 1.2 1 1.8 2.8 1.3 3.5 1 .1-.8.4-1.3.7-1.6-2.6-.3-5.3-1.3-5.3-5.7 0-1.3.5-2.3 1.2-3.1-.1-.3-.5-1.5.1-3.1 0 0 1-.3 3.2 1.2a11 11 0 0 1 5.8 0c2.2-1.5 3.2-1.2 3.2-1.2.6 1.6.2 2.8.1 3.1.8.8 1.2 1.8 1.2 3.1 0 4.4-2.7 5.4-5.3 5.7.4.4.8 1.1.8 2.2v3.3c0 .3.2.7.8.6A11.5 11.5 0 0 0 12 .5z"
      />
    </svg>
  )
}
