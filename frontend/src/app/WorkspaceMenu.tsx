import { useEffect, useRef, type ReactNode } from 'react';

export function WorkspaceMenu({ label, children, summary }: { label: string; children: ReactNode; summary: ReactNode }) {
  const details = useRef<HTMLDetailsElement>(null);

  useEffect(() => {
    function closeOutside(event: PointerEvent) {
      if (details.current && event.target instanceof Node && !details.current.contains(event.target)) {
        details.current.open = false;
      }
    }
    document.addEventListener('pointerdown', closeOutside);
    return () => document.removeEventListener('pointerdown', closeOutside);
  }, []);

  return <details className="workspace-menu" ref={details} onKeyDown={event => {
    if (event.key !== 'Escape' || !details.current?.open) return;
    event.stopPropagation();
    details.current.open = false;
    details.current.querySelector('summary')?.focus();
  }}>
    <summary aria-label={label}>{summary}</summary>
    <div className="workspace-menu-panel" onClick={event => {
      if (event.target instanceof Element && event.target.closest('a, button') && details.current) {
        details.current.open = false;
      }
    }}>{children}</div>
  </details>;
}
