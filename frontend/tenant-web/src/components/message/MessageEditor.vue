<template>
  <el-dialog
    v-model="visible"
    :title="isEdit ? '编辑站内信' : '创建站内信'"
    width="700px"
    @close="handleClose"
  >
    <el-form
      ref="formRef"
      :model="form"
      :rules="rules"
      label-width="100px"
    >
      <el-form-item label="消息标题" prop="title">
        <el-input
          v-model="form.title"
          placeholder="请输入消息标题"
          maxlength="200"
          show-word-limit
        />
      </el-form-item>

      <el-form-item label="消息类型" prop="type">
        <el-select v-model="form.type" placeholder="请选择消息类型" style="width: 100%">
          <el-option
            v-for="(item, key) in MESSAGE_TYPE_MAP"
            :key="key"
            :label="item.label"
            :value="key"
          >
            <span :style="{ color: item.color }">{{ item.label }}</span>
          </el-option>
        </el-select>
      </el-form-item>

      <el-form-item label="消息内容" prop="content">
        <el-input
          v-model="form.content"
          type="textarea"
          :rows="6"
          placeholder="请输入消息内容"
          maxlength="5000"
          show-word-limit
        />
      </el-form-item>

      <el-form-item label="封面图片">
        <el-input v-model="form.cover_image" placeholder="请输入封面图片URL（可选）" />
      </el-form-item>

      <el-form-item label="跳转链接">
        <el-row :gutter="10">
          <el-col :span="8">
            <el-select v-model="form.link_type" placeholder="链接类型" clearable>
              <el-option label="内部链接" value="internal" />
              <el-option label="外部链接" value="external" />
            </el-select>
          </el-col>
          <el-col :span="16">
            <el-input v-model="form.link_url" placeholder="请输入跳转链接（可选）" />
          </el-col>
        </el-row>
      </el-form-item>

      <el-divider content-position="left">发送设置</el-divider>

      <el-form-item label="发送对象" prop="target_type">
        <el-radio-group v-model="form.target_type" @change="handleTargetTypeChange">
          <el-radio value="all">全部用户</el-radio>
          <el-radio value="selected">指定用户</el-radio>
          <el-radio value="level">按等级</el-radio>
          <el-radio value="tag">按标签</el-radio>
        </el-radio-group>
      </el-form-item>

      <el-form-item v-if="form.target_type === 'selected'" label="选择用户" prop="target_ids">
        <el-select
          v-model="form.target_ids"
          multiple
          filterable
          remote
          reserve-keyword
          placeholder="搜索并选择用户"
          :remote-method="searchMembers"
          :loading="searchingMembers"
          style="width: 100%"
        >
          <el-option
            v-for="member in searchedMembers"
            :key="member.id"
            :label="`${member.nickname} (${member.phone || 'N/A'})`"
            :value="member.id"
          />
        </el-select>
      </el-form-item>

      <el-form-item v-if="form.target_type === 'level'" label="选择等级" prop="target_level">
        <el-select v-model="form.target_level" placeholder="请选择会员等级" style="width: 100%">
          <el-option label="普通会员" value="normal" />
          <el-option label="白银会员" value="silver" />
          <el-option label="黄金会员" value="gold" />
          <el-option label="铂金会员" value="platinum" />
          <el-option label="钻石会员" value="diamond" />
        </el-select>
      </el-form-item>

      <el-form-item v-if="form.target_type === 'tag'" label="选择标签" prop="target_tag_id">
        <el-select
          v-model="form.target_tag_id"
          placeholder="请选择用户标签"
          style="width: 100%"
          filterable
        >
          <el-option
            v-for="tag in allTags"
            :key="tag.id"
            :label="tag.name"
            :value="tag.id"
          >
            <el-tag :color="tag.color || '#409EFF'" effect="dark" size="small">
              {{ tag.name }}
            </el-tag>
          </el-option>
        </el-select>
      </el-form-item>

      <el-form-item label="发送方式">
        <el-radio-group v-model="sendMode">
          <el-radio value="now">立即发送</el-radio>
          <el-radio value="scheduled">定时发送</el-radio>
          <el-radio value="draft">保存草稿</el-radio>
        </el-radio-group>
      </el-form-item>

      <el-form-item v-if="sendMode === 'scheduled'" label="发送时间" prop="scheduled_at">
        <el-date-picker
          v-model="form.scheduled_at"
          type="datetime"
          placeholder="选择发送时间"
          :disabled-date="disabledDate"
          style="width: 100%"
        />
      </el-form-item>
    </el-form>

    <template #footer>
      <el-button @click="handleClose">取消</el-button>
      <el-button type="primary" @click="handleSubmit" :loading="submitting">
        {{ submitButtonText }}
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import {
  createSiteMessage,
  updateSiteMessage,
  sendSiteMessage,
  MESSAGE_TYPE_MAP,
  type SiteMessage,
  type SiteMessageType,
  type SiteMessageTargetType
} from '@/api/siteMessage'
import { getMemberList, type Member } from '@/api/member'
import { getAllUserTags, type UserTag } from '@/api/userTag'

const props = defineProps<{
  modelValue: boolean
  message?: SiteMessage | null
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'success'): void
}>()

const visible = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})

const isEdit = computed(() => !!props.message)

const formRef = ref<FormInstance>()
const submitting = ref(false)
const sendMode = ref<'now' | 'scheduled' | 'draft'>('draft')

// Member search
const searchedMembers = ref<Member[]>([])
const searchingMembers = ref(false)

// Tags
const allTags = ref<UserTag[]>([])

const form = reactive({
  title: '',
  content: '',
  type: 'system' as SiteMessageType,
  target_type: 'all' as SiteMessageTargetType,
  target_ids: [] as string[],
  target_level: '',
  target_tag_id: '',
  cover_image: '',
  link_url: '',
  link_type: '',
  scheduled_at: null as Date | null
})

const rules: FormRules = {
  title: [
    { required: true, message: '请输入消息标题', trigger: 'blur' },
    { max: 200, message: '标题不能超过200个字符', trigger: 'blur' }
  ],
  content: [
    { required: true, message: '请输入消息内容', trigger: 'blur' },
    { max: 5000, message: '内容不能超过5000个字符', trigger: 'blur' }
  ],
  type: [
    { required: true, message: '请选择消息类型', trigger: 'change' }
  ],
  target_type: [
    { required: true, message: '请选择发送对象', trigger: 'change' }
  ],
  target_ids: [
    {
      validator: (_rule, value, callback) => {
        if (form.target_type === 'selected' && (!value || value.length === 0)) {
          callback(new Error('请选择用户'))
        } else {
          callback()
        }
      },
      trigger: 'change'
    }
  ],
  target_level: [
    {
      validator: (_rule, value, callback) => {
        if (form.target_type === 'level' && !value) {
          callback(new Error('请选择会员等级'))
        } else {
          callback()
        }
      },
      trigger: 'change'
    }
  ],
  target_tag_id: [
    {
      validator: (_rule, value, callback) => {
        if (form.target_type === 'tag' && !value) {
          callback(new Error('请选择用户标签'))
        } else {
          callback()
        }
      },
      trigger: 'change'
    }
  ],
  scheduled_at: [
    {
      validator: (_rule, value, callback) => {
        if (sendMode.value === 'scheduled' && !value) {
          callback(new Error('请选择发送时间'))
        } else {
          callback()
        }
      },
      trigger: 'change'
    }
  ]
}

const submitButtonText = computed(() => {
  if (sendMode.value === 'now') return '立即发送'
  if (sendMode.value === 'scheduled') return '设置定时发送'
  return isEdit.value ? '保存' : '保存草稿'
})

// Watch for message changes to populate form
watch(() => props.message, (msg) => {
  if (msg) {
    form.title = msg.title
    form.content = msg.content
    form.type = msg.type
    form.target_type = msg.target_type
    form.target_ids = msg.target_ids || []
    form.target_level = msg.target_level || ''
    form.target_tag_id = msg.target_tag_id || ''
    form.cover_image = msg.cover_image || ''
    form.link_url = msg.link_url || ''
    form.link_type = msg.link_type || ''
    form.scheduled_at = msg.scheduled_at ? new Date(msg.scheduled_at) : null
    
    if (msg.status === 'scheduled') {
      sendMode.value = 'scheduled'
    } else {
      sendMode.value = 'draft'
    }
  } else {
    resetForm()
  }
}, { immediate: true })

// Load tags when dialog opens
watch(visible, async (val) => {
  if (val) {
    try {
      allTags.value = await getAllUserTags()
    } catch (error) {
      console.error('Failed to load tags:', error)
    }
  }
})

function resetForm() {
  form.title = ''
  form.content = ''
  form.type = 'system'
  form.target_type = 'all'
  form.target_ids = []
  form.target_level = ''
  form.target_tag_id = ''
  form.cover_image = ''
  form.link_url = ''
  form.link_type = ''
  form.scheduled_at = null
  sendMode.value = 'draft'
  searchedMembers.value = []
}

function handleClose() {
  formRef.value?.resetFields()
  resetForm()
  visible.value = false
}

function handleTargetTypeChange() {
  form.target_ids = []
  form.target_level = ''
  form.target_tag_id = ''
}

async function searchMembers(query: string) {
  if (!query) {
    searchedMembers.value = []
    return
  }

  searchingMembers.value = true
  try {
    const result = await getMemberList({ keyword: query, page: 1, per_page: 20 })
    searchedMembers.value = result.data || []
  } catch (error) {
    console.error('Failed to search members:', error)
    searchedMembers.value = []
  } finally {
    searchingMembers.value = false
  }
}

function disabledDate(time: Date) {
  return time.getTime() < Date.now() - 8.64e7 // Disable past dates
}

async function handleSubmit() {
  if (!formRef.value) return

  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return

  submitting.value = true
  try {
    const data = {
      title: form.title,
      content: form.content,
      type: form.type,
      target_type: form.target_type,
      target_ids: form.target_type === 'selected' ? form.target_ids : undefined,
      target_level: form.target_type === 'level' ? form.target_level : undefined,
      target_tag_id: form.target_type === 'tag' ? form.target_tag_id : undefined,
      cover_image: form.cover_image || undefined,
      link_url: form.link_url || undefined,
      link_type: form.link_type || undefined,
      scheduled_at: sendMode.value === 'scheduled' && form.scheduled_at
        ? form.scheduled_at.toISOString()
        : undefined,
      send_now: sendMode.value === 'now'
    }

    if (isEdit.value && props.message) {
      await updateSiteMessage(props.message.id, data)
      
      // If send now, also trigger send
      if (sendMode.value === 'now') {
        await sendSiteMessage(props.message.id)
      } else if (sendMode.value === 'scheduled' && form.scheduled_at) {
        await sendSiteMessage(props.message.id, { scheduled_at: form.scheduled_at.toISOString() })
      }
      
      ElMessage.success('站内信更新成功')
    } else {
      await createSiteMessage(data)
      ElMessage.success(sendMode.value === 'now' ? '站内信发送成功' : '站内信创建成功')
    }

    emit('success')
    handleClose()
  } catch (error: any) {
    const message = error?.response?.data?.error || '操作失败'
    ElMessage.error(message)
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.el-divider {
  margin: 20px 0;
}
</style>
