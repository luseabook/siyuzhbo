import type { PageConfig } from '@/api/diy'
import type { DIYComponent, FooterConfig } from '@/components/diy/components/types'

export interface EditorStateSnapshot {
  components: DIYComponent[]
  pageConfig: PageConfig
  footerConfig: FooterConfig
}

export function createEditorSnapshot(state: EditorStateSnapshot): string {
  return JSON.stringify(state)
}

export function restoreEditorSnapshot(snapshot: string): EditorStateSnapshot {
  return JSON.parse(snapshot) as EditorStateSnapshot
}
