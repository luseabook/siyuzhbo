import { shallowMount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'

vi.mock('element-plus', async () => {
  const actual = await vi.importActual<typeof import('element-plus')>('element-plus')

  return {
    ...actual,
    ElMessage: {
      success: vi.fn(),
      error: vi.fn(),
      warning: vi.fn(),
    },
  }
})

vi.mock('@/api/live', () => ({
  getLiveRoom: vi.fn(),
  createLiveRoom: vi.fn(),
  updateLiveRoom: vi.fn(),
  getAllAnchors: vi.fn(),
}))

import LiveRoomForm from './LiveRoomForm.vue'
import { getAllAnchors, getLiveRoom, updateLiveRoom } from '@/api/live'

const passthroughStub = {
  template: '<div><slot /><slot name="title" /><slot name="footer" /></div>',
}

describe('LiveRoomForm', () => {
  it('includes live room type when updating an existing room', async () => {
    vi.mocked(getAllAnchors).mockResolvedValue([])
    vi.mocked(getLiveRoom).mockResolvedValue({
      id: 'room-1',
      name: '测试直播间',
      type: 'video',
      display_mode: 'vertical',
      view_mode: 'free',
      status: 'pending',
      view_count: 0,
      like_count: 0,
      sales_amount: 0,
      order_count: 0,
      enable_playback: false,
      is_visible: true,
      use_rts: false,
      created_at: '2026-05-28T00:00:00Z',
      updated_at: '2026-05-28T00:00:00Z',
    })
    vi.mocked(updateLiveRoom).mockResolvedValue({
      id: 'room-1',
      name: '测试直播间',
      type: 'playback',
      display_mode: 'vertical',
      view_mode: 'free',
      status: 'pending',
      view_count: 0,
      like_count: 0,
      sales_amount: 0,
      order_count: 0,
      enable_playback: false,
      is_visible: true,
      use_rts: false,
      created_at: '2026-05-28T00:00:00Z',
      updated_at: '2026-05-28T00:00:00Z',
    })

    const wrapper = shallowMount(LiveRoomForm, {
      props: {
        modelValue: false,
        roomId: 'room-1',
      },
      global: {
        stubs: {
          'el-dialog': passthroughStub,
          'el-form': passthroughStub,
          'el-form-item': passthroughStub,
          'el-input': true,
          'el-row': passthroughStub,
          'el-col': passthroughStub,
          'el-date-picker': true,
          'el-select': passthroughStub,
          'el-option': true,
          'el-avatar': passthroughStub,
          'el-icon': passthroughStub,
          'el-switch': true,
          'el-collapse': passthroughStub,
          'el-collapse-item': passthroughStub,
          'el-button': passthroughStub,
          ImagePicker: true,
        },
        directives: {
          loading: () => undefined,
        },
      },
    })

    await wrapper.setProps({ modelValue: true })

    await vi.waitFor(() => {
      expect(getLiveRoom).toHaveBeenCalledWith('room-1')
    })

    const vm = wrapper.vm as unknown as {
      formData: {
        type: 'video' | 'playback'
      }
      formRef: {
        validate: (callback: (valid: boolean) => Promise<void> | void) => Promise<void>
      } | null
      handleSubmit: () => Promise<void>
    }

    vm.formData.type = 'playback'
    vm.formRef = {
      validate: async (callback) => {
        await callback(true)
      },
    }

    await vm.handleSubmit()

    expect(updateLiveRoom).toHaveBeenCalledWith(
      'room-1',
      expect.objectContaining({
        type: 'playback',
      })
    )
  })
})
