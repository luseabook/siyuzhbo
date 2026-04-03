<template>
  <el-dialog
    :model-value="modelValue"
    :title="isEdit ? '编辑文章' : '创建文章'"
    width="900px"
    @update:model-value="$emit('update:modelValue', $event)"
    @close="handleClose"
  >
    <el-form
      ref="formRef"
      :model="form"
      :rules="rules"
      label-width="100px"
      v-loading="loading"
    >
      <el-row :gutter="20">
        <el-col :span="12">
          <el-form-item label="文章标题" prop="title">
            <el-input v-model="form.title" placeholder="请输入文章标题" maxlength="200" show-word-limit />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="所属分类" prop="category_id">
            <el-select v-model="form.category_id" placeholder="请选择分类" style="width: 100%">
              <el-option
                v-for="cat in categories"
                :key="cat.id"
                :label="cat.name"
                :value="cat.id"
              />
            </el-select>
          </el-form-item>
        </el-col>
      </el-row>

      <el-row :gutter="20">
        <el-col :span="12">
          <el-form-item label="作者" prop="author">
            <el-input v-model="form.author" placeholder="请输入作者名称" maxlength="50" />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="排序" prop="sort_order">
            <el-input-number v-model="form.sort_order" :min="0" :max="9999" style="width: 100%" />
          </el-form-item>
        </el-col>
      </el-row>

      <el-form-item label="封面图片" prop="cover">
        <div class="cover-upload">
          <el-upload
            class="cover-uploader"
            :action="uploadUrl"
            :headers="uploadHeaders"
            :show-file-list="false"
            :on-success="handleCoverSuccess"
            :before-upload="beforeCoverUpload"
            accept="image/*"
          >
            <el-image
              v-if="form.cover"
              :src="form.cover"
              fit="cover"
              class="cover-image"
            />
            <el-icon v-else class="cover-uploader-icon"><Plus /></el-icon>
          </el-upload>
          <el-button v-if="form.cover" type="danger" link @click="form.cover = ''">
            删除封面
          </el-button>
        </div>
        <div class="upload-tip">建议尺寸: 750x400px，支持 jpg/png 格式</div>
      </el-form-item>

      <el-form-item label="文章摘要" prop="summary">
        <el-input
          v-model="form.summary"
          type="textarea"
          :rows="3"
          placeholder="请输入文章摘要（可选）"
          maxlength="500"
          show-word-limit
        />
      </el-form-item>

      <el-form-item label="文章内容" prop="content">
        <div class="editor-container">
          <el-input
            v-model="form.content"
            type="textarea"
            :rows="15"
            placeholder="请输入文章内容（支持HTML格式）"
          />
        </div>
      </el-form-item>

      <el-form-item label="发布状态" prop="status" v-if="!isEdit">
        <el-radio-group v-model="form.status">
          <el-radio value="draft">保存为草稿</el-radio>
          <el-radio value="published">立即发布</el-radio>
        </el-radio-group>
      </el-form-item>
    </el-form>

    <template #footer>
      <el-button @click="handleClose">取消</el-button>
      <el-button type="primary" @click="handleSubmit" :loading="submitting">
        {{ isEdit ? '保存' : '创建' }}
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch } from 'vue'
import { ElMessage, type FormInstance, type FormRules, type UploadProps } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import {
  createArticle,
  updateArticle,
  getArticle,
  type Article,
  type ArticleCategory
} from '@/api/article'

const props = defineProps<{
  modelValue: boolean
  article: Article | null
  categories: ArticleCategory[]
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'success'): void
}>()

const formRef = ref<FormInstance>()
const loading = ref(false)
const submitting = ref(false)

const isEdit = computed(() => !!props.article)

// Upload config
const uploadUrl = '/api/v1/operator/upload/image'
const uploadHeaders = computed(() => ({
  Authorization: `Bearer ${localStorage.getItem('tenant_token') || ''}`
}))

// Form data
const form = reactive({
  category_id: '',
  title: '',
  cover: '',
  summary: '',
  content: '',
  author: '',
  sort_order: 0,
  status: 'draft' as 'draft' | 'published'
})

// Form rules
const rules: FormRules = {
  title: [
    { required: true, message: '请输入文章标题', trigger: 'blur' },
    { max: 200, message: '标题不能超过200个字符', trigger: 'blur' }
  ],
  category_id: [
    { required: true, message: '请选择文章分类', trigger: 'change' }
  ],
  content: [
    { required: true, message: '请输入文章内容', trigger: 'blur' }
  ]
}

// Watch for article changes
watch(() => props.article, async (newArticle) => {
  if (newArticle) {
    loading.value = true
    try {
      // Load full article data
      const fullArticle = await getArticle(newArticle.id)
      form.category_id = fullArticle.category_id
      form.title = fullArticle.title
      form.cover = fullArticle.cover || ''
      form.summary = fullArticle.summary || ''
      form.content = fullArticle.content
      form.author = fullArticle.author || ''
      form.sort_order = fullArticle.sort_order || 0
    } catch (error) {
      console.error('Failed to load article:', error)
      ElMessage.error('加载文章失败')
    } finally {
      loading.value = false
    }
  } else {
    resetForm()
  }
}, { immediate: true })

// Reset form
function resetForm() {
  form.category_id = ''
  form.title = ''
  form.cover = ''
  form.summary = ''
  form.content = ''
  form.author = ''
  form.sort_order = 0
  form.status = 'draft'
  formRef.value?.resetFields()
}

// Handle close
function handleClose() {
  emit('update:modelValue', false)
  resetForm()
}

// Handle cover upload success
const handleCoverSuccess: UploadProps['onSuccess'] = (response) => {
  if (response.url) {
    form.cover = response.url
  }
}

// Before cover upload
const beforeCoverUpload: UploadProps['beforeUpload'] = (rawFile) => {
  const isImage = rawFile.type.startsWith('image/')
  const isLt5M = rawFile.size / 1024 / 1024 < 5

  if (!isImage) {
    ElMessage.error('只能上传图片文件')
    return false
  }
  if (!isLt5M) {
    ElMessage.error('图片大小不能超过 5MB')
    return false
  }
  return true
}

// Handle submit
async function handleSubmit() {
  if (!formRef.value) return

  await formRef.value.validate(async (valid) => {
    if (!valid) return

    submitting.value = true
    try {
      if (isEdit.value && props.article) {
        await updateArticle(props.article.id, {
          category_id: form.category_id,
          title: form.title,
          cover: form.cover,
          summary: form.summary,
          content: form.content,
          author: form.author,
          sort_order: form.sort_order
        })
        ElMessage.success('文章更新成功')
      } else {
        await createArticle({
          category_id: form.category_id,
          title: form.title,
          cover: form.cover,
          summary: form.summary,
          content: form.content,
          author: form.author,
          sort_order: form.sort_order,
          status: form.status
        })
        ElMessage.success('文章创建成功')
      }
      emit('success')
      handleClose()
    } catch (error: any) {
      const msg = error?.response?.data?.error || (isEdit.value ? '更新失败' : '创建失败')
      ElMessage.error(msg)
    } finally {
      submitting.value = false
    }
  })
}
</script>

<style scoped>
.cover-upload {
  display: flex;
  align-items: flex-end;
  gap: 10px;
}

.cover-uploader {
  width: 200px;
  height: 120px;
}

.cover-uploader :deep(.el-upload) {
  width: 200px;
  height: 120px;
  border: 1px dashed #d9d9d9;
  border-radius: 6px;
  cursor: pointer;
  position: relative;
  overflow: hidden;
  transition: border-color 0.3s;
}

.cover-uploader :deep(.el-upload:hover) {
  border-color: #409eff;
}

.cover-image {
  width: 200px;
  height: 120px;
}

.cover-uploader-icon {
  font-size: 28px;
  color: #8c939d;
  width: 200px;
  height: 120px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.upload-tip {
  font-size: 12px;
  color: #909399;
  margin-top: 8px;
}

.editor-container {
  width: 100%;
}

.editor-container :deep(.el-textarea__inner) {
  font-family: monospace;
}
</style>
