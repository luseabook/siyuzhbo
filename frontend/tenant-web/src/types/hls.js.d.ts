declare module 'hls.js' {
  export interface HlsConfig {
    enableWorker?: boolean
    lowLatencyMode?: boolean
    backBufferLength?: number
    maxBufferLength?: number
    maxMaxBufferLength?: number
    maxBufferSize?: number
    maxBufferHole?: number
    startLevel?: number
    autoStartLoad?: boolean
    debug?: boolean
  }

  export interface HlsEvents {
    MANIFEST_PARSED: string
    LEVEL_LOADED: string
    FRAG_LOADED: string
    ERROR: string
    MEDIA_ATTACHED: string
    MEDIA_DETACHED: string
  }

  export interface HlsErrorTypes {
    NETWORK_ERROR: string
    MEDIA_ERROR: string
    KEY_SYSTEM_ERROR: string
    MUX_ERROR: string
    OTHER_ERROR: string
  }

  export default class Hls {
    static isSupported(): boolean
    static readonly Events: HlsEvents
    static readonly ErrorTypes: HlsErrorTypes

    constructor(config?: HlsConfig)
    
    loadSource(url: string): void
    attachMedia(media: HTMLMediaElement): void
    detachMedia(): void
    startLoad(startPosition?: number): void
    stopLoad(): void
    recoverMediaError(): void
    destroy(): void
    
    on(event: string, callback: (...args: any[]) => void): void
    off(event: string, callback: (...args: any[]) => void): void
  }
}
