import { shallowMount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'

vi.mock('vue-router', async () => {
  const actual = await vi.importActual<typeof import('vue-router')>('vue-router')

  return {
    ...actual,
    useRouter: () => router,
  }
})

import router from '@/router'
import LiveList from './list.vue'

vi.mock('@/api/live', () => ({
  getLiveRooms: vi.fn(),
  deleteLiveRoom: vi.fn(),
  copyLiveRoom: vi.fn(),
  startLive: vi.fn(),
  endLive: vi.fn(),
  setRoomVisibility: vi.fn(),
  setRoomRts: vi.fn(),
}))

import { getLiveRooms } from '@/api/live'

const passthroughStub = {
  template: '<div><slot /><slot name="header" /><slot name="footer" /></div>',
}

describe('LiveList control panel navigation', () => {
  it('opens the tenant live screen using the router-resolved href', async () => {
    vi.mocked(getLiveRooms).mockResolvedValue({
      data: [],
      total: 0,
      page: 1,
      per_page: 20,
    })

    const openSpy = vi.spyOn(window, 'open').mockImplementation(() => null)

    const wrapper = shallowMount(LiveList, {
      global: {
        stubs: {
          'el-card': passthroughStub,
          'el-form': passthroughStub,
          'el-form-item': passthroughStub,
          'el-input': true,
          'el-select': passthroughStub,
          'el-option': true,
          'el-table': true,
          'el-table-column': true,
          'el-image': true,
          'el-tag': passthroughStub,
          'el-switch': true,
          'el-tooltip': passthroughStub,
          'el-dropdown': passthroughStub,
          'el-dropdown-menu': passthroughStub,
          'el-dropdown-item': passthroughStub,
          'el-button': passthroughStub,
          'el-icon': passthroughStub,
          'el-pagination': true,
          'el-dialog': passthroughStub,
          'el-date-picker': true,
          LiveRoomForm: true,
          PushStreamPanel: true,
          LiveRoomConfigPanel: true,
          LiveRoomSharePanel: true,
          AnchorManageDialog: true,
        },
        directives: {
          loading: () => undefined,
        },
      },
    })

    await vi.waitFor(() => {
      expect(getLiveRooms).toHaveBeenCalled()
    })

    const vm = wrapper.vm as unknown as {
      goToScreen: (row: { id: string }) => void
    }

    vm.goToScreen({ id: 'room-1' })

    expect(openSpy).toHaveBeenCalledWith(
      router.resolve({ name: 'LiveScreen', params: { roomId: 'room-1' } }).href,
      '_blank'
    )

    openSpy.mockRestore()
  })
})
