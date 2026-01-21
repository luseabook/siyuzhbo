declare module 'flv.js' {
  export interface FlvPlayerConfig {
    type: 'flv' | 'mp4'
    url: string
    isLive?: boolean
    hasAudio?: boolean
    hasVideo?: boolean
    cors?: boolean
    withCredentials?: boolean
    duration?: number
    filesize?: number
  }

  export interface FlvPlayerOptions {
    enableWorker?: boolean
    enableStashBuffer?: boolean
    stashInitialSize?: number
    isLive?: boolean
    lazyLoad?: boolean
    lazyLoadMaxDuration?: number
    lazyLoadRecoverDuration?: number
    deferLoadAfterSourceOpen?: boolean
    autoCleanupSourceBuffer?: boolean
    autoCleanupMaxBackwardDuration?: number
    autoCleanupMinBackwardDuration?: number
    fixAudioTimestampGap?: boolean
    accurateSeek?: boolean
    seekType?: 'range' | 'param' | 'custom'
    seekParamStart?: string
    seekParamEnd?: string
    rangeLoadZeroStart?: boolean
    customSeekHandler?: any
    reuseRedirectedURL?: boolean
    headers?: Record<string, string>
  }

  export interface FlvPlayer {
    attachMediaElement(element: HTMLMediaElement): void
    load(): void
    play(): Promise<void>
    pause(): void
    unload(): void
    detachMediaElement(): void
    destroy(): void
    on(event: string, callback: (...args: any[]) => void): void
    off(event: string, callback: (...args: any[]) => void): void
  }

  export const Events: {
    ERROR: string
    LOADING_COMPLETE: string
    RECOVERED_EARLY_EOF: string
    MEDIA_INFO: string
    METADATA_ARRIVED: string
    SCRIPTDATA_ARRIVED: string
    STATISTICS_INFO: string
  }

  export const ErrorTypes: {
    NETWORK_ERROR: string
    MEDIA_ERROR: string
    OTHER_ERROR: string
  }

  export const ErrorDetails: {
    NETWORK_EXCEPTION: string
    NETWORK_STATUS_CODE_INVALID: string
    NETWORK_TIMEOUT: string
    NETWORK_UNRECOVERABLE_EARLY_EOF: string
    MEDIA_MSE_ERROR: string
    MEDIA_FORMAT_ERROR: string
    MEDIA_FORMAT_UNSUPPORTED: string
    MEDIA_CODEC_UNSUPPORTED: string
  }

  export function isSupported(): boolean
  export function createPlayer(config: FlvPlayerConfig, options?: FlvPlayerOptions): FlvPlayer

  const flvjs: {
    isSupported: typeof isSupported
    createPlayer: typeof createPlayer
    Events: typeof Events
    ErrorTypes: typeof ErrorTypes
    ErrorDetails: typeof ErrorDetails
  }

  export default flvjs
}
