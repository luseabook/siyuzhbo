export { default as ComponentPanel } from './ComponentPanel.vue'
export { default as PhonePreview } from './PhonePreview.vue'
export { default as PropertyPanel } from './PropertyPanel.vue'
export { default as LinkSelector } from './LinkSelector.vue'
export { default as DiyEditor } from './DiyEditor.vue'
export { default as TemplateLibrary } from './TemplateLibrary.vue'
export { default as SaveAsTemplateDialog } from './SaveAsTemplateDialog.vue'
export { default as PreviewDialog } from './PreviewDialog.vue'

// Export property editors
export { default as CommonPropsEditor } from './props/CommonPropsEditor.vue'
export { default as PageSettingsEditor } from './props/PageSettingsEditor.vue'
export { default as FooterConfigEditor } from './props/FooterConfigEditor.vue'

// Export types
export * from './components/types'
export * from './components/defaults'
export { HistoryManager } from './HistoryManager'

// Export serialization utilities
export {
  serializeConfig,
  deserializeConfig,
  normalizeConfig,
  createEmptyConfig,
  configsAreEquivalent,
  cloneConfig
} from './serialization'
