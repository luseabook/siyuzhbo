<template>
  <div class="category-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>商品分类</span>
          <el-button type="primary" @click="handleCreate">添加分类</el-button>
        </div>
      </template>
      
      <el-table :data="categories" v-loading="loading" row-key="id">
        <el-table-column label="序号" width="70" align="center">
          <template #default="{ $index }">
            {{ (currentPage - 1) * pageSize + $index + 1 }}
          </template>
        </el-table-column>
        <el-table-column label="图标" width="80">
          <template #default="{ row }">
            <span v-if="row.icon" class="emoji-icon">{{ row.icon }}</span>
            <span v-else class="no-icon">-</span>
          </template>
        </el-table-column>
        <el-table-column prop="name" label="分类名称" />
        <el-table-column prop="sort" label="排序" width="100" sortable />
        <el-table-column prop="product_count" label="商品数量" width="100" />
        <el-table-column label="操作" width="180" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="handleEdit(row)">编辑</el-button>
            <el-popconfirm 
              title="确定删除该分类吗？" 
              @confirm="handleDelete(row)"
              :disabled="row.product_count > 0"
            >
              <template #reference>
                <el-button 
                  size="small" 
                  type="danger" 
                  :disabled="row.product_count > 0"
                  :title="row.product_count > 0 ? '该分类下有商品，无法删除' : ''"
                >删除</el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
      
      <div class="pagination-wrapper" v-if="total > pageSize">
        <el-pagination
          v-model:current-page="currentPage"
          :page-size="pageSize"
          :total="total"
          layout="total, prev, pager, next"
          @current-change="fetchCategories"
        />
      </div>
    </el-card>

    <!-- 添加/编辑分类弹窗 -->
    <el-dialog 
      v-model="dialogVisible" 
      :title="isEdit ? '编辑分类' : '添加分类'"
      width="500px"
      @close="resetForm"
    >
      <el-form ref="formRef" :model="form" :rules="rules" label-width="80px">
        <el-form-item label="分类名称" prop="name">
          <el-input v-model="form.name" placeholder="请输入分类名称" maxlength="50" show-word-limit />
        </el-form-item>
        <el-form-item label="分类图标" prop="icon">
          <div class="emoji-selector">
            <div class="selected-emoji" @click="showEmojiPicker = !showEmojiPicker">
              <span v-if="form.icon" class="emoji-preview">{{ form.icon }}</span>
              <span v-else class="emoji-placeholder">点击选择图标</span>
              <el-icon><ArrowDown /></el-icon>
            </div>
            <div v-if="showEmojiPicker" class="emoji-picker">
              <div class="emoji-category" v-for="(emojis, category) in emojiLibrary" :key="category">
                <div class="emoji-category-title">{{ category }}</div>
                <div class="emoji-grid">
                  <span 
                    v-for="emoji in emojis" 
                    :key="emoji"
                    class="emoji-item"
                    :class="{ active: form.icon === emoji }"
                    @click="selectEmoji(emoji)"
                  >{{ emoji }}</span>
                </div>
              </div>
            </div>
            <el-button v-if="form.icon" size="small" @click="form.icon = ''" style="margin-left: 10px">清除</el-button>
          </div>
        </el-form-item>
        <el-form-item label="排序" prop="sort">
          <el-input-number v-model="form.sort" :min="0" :max="9999" />
          <span class="form-tip" style="margin-left: 10px">数值越小越靠前</span>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit" :loading="submitting">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, onUnmounted } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { ArrowDown } from '@element-plus/icons-vue'
import { 
  getCategoryList, 
  createCategory, 
  updateCategory, 
  deleteCategory,
  type Category 
} from '../../api/product'

const loading = ref(false)
const submitting = ref(false)
const categories = ref<Category[]>([])
const total = ref(0)
const currentPage = ref(1)
const pageSize = 20
const dialogVisible = ref(false)
const isEdit = ref(false)
const editingId = ref('')
const formRef = ref<FormInstance>()
const showEmojiPicker = ref(false)

// 表情图标库
const emojiLibrary = {
  '购物': ['🛒', '🛍️', '💳', '🏷️', '🎁', '📦', '🎀', '💰', '💵', '🪙'],
  '服饰': ['👗', '👔', '👕', '👖', '👚', '👘', '👙', '👠', '👟', '👞', '👢', '👜', '👝', '🎒', '👒', '🧢', '👑', '💍', '👓', '🕶️'],
  '美妆': ['💄', '💅', '💋', '👄', '🧴', '🧼', '🪥', '🪮', '💇', '💆'],
  '食品': ['🍎', '🍊', '🍋', '🍇', '🍓', '🍒', '🍑', '🥝', '🍌', '🍉', '🍈', '🥭', '🍍', '🥥', '🥑', '🍆', '🥒', '🥬', '🥦', '🧅', '🧄', '🥕', '🌽', '🥔', '🍠', '🥐', '🍞', '🥖', '🧀', '🥚', '🍳', '🥓', '🥩', '🍗', '🍖', '🌭', '🍔', '🍟', '🍕', '🥪', '🥗', '🍜', '🍝', '🍣', '🍱', '🍛', '🍚', '🍙', '🍘', '🍢', '🍡', '🍧', '🍨', '🍦', '🥧', '🧁', '🍰', '🎂', '🍮', '🍭', '🍬', '🍫', '🍿', '🍩', '🍪', '🌰', '🥜', '🍯', '🥛', '🍼', '☕', '🍵', '🧃', '🥤', '🍶', '🍺', '🍻', '🥂', '🍷', '🥃', '🍸', '🍹', '🧉'],
  '数码': ['📱', '💻', '🖥️', '🖨️', '⌨️', '🖱️', '💾', '💿', '📀', '🎮', '🕹️', '📷', '📸', '📹', '🎥', '📺', '📻', '🎧', '🎤', '🔌', '🔋', '💡', '🔦', '📡', '⏰', '⌚', '📞', '☎️'],
  '家居': ['🏠', '🏡', '🛋️', '🛏️', '🚿', '🛁', '🚽', '🪑', '🚪', '🪟', '🛎️', '🧹', '🧺', '🧻', '🪣', '🧽', '🪥', '🧴', '🔑', '🗝️', '🪤', '🧲', '🪜', '🧰', '🔧', '🔨', '🪛', '🔩', '⚙️', '🪚', '🔪', '🍴', '🥄', '🥢', '🫕', '🍳', '🥘', '🍲', '🫖', '☕'],
  '母婴': ['👶', '🍼', '🧒', '👧', '👦', '🎒', '🧸', '🪆', '🎠', '🎡', '🎢', '🎪'],
  '运动': ['⚽', '🏀', '🏈', '⚾', '🥎', '🎾', '🏐', '🏉', '🥏', '🎱', '🪀', '🏓', '🏸', '🏒', '🏑', '🥍', '🏏', '🪃', '🥅', '⛳', '🪁', '🏹', '🎣', '🤿', '🥊', '🥋', '🎽', '🛹', '🛼', '🛷', '⛸️', '🥌', '🎿', '⛷️', '🏂', '🪂', '🏋️', '🤸', '🤺', '⛹️', '🤾', '🏌️', '🏇', '🧘', '🏄', '🏊', '🤽', '🚣', '🧗', '🚴', '🚵', '🏆', '🥇', '🥈', '🥉', '🏅', '🎖️', '🎗️'],
  '珠宝': ['💎', '💍', '👑', '📿', '💫', '✨', '⭐', '🌟', '💖', '❤️', '🧡', '💛', '💚', '💙', '💜', '🖤', '🤍', '🤎', '💝', '💘'],
  '其他': ['🎵', '🎶', '🎼', '🎹', '🥁', '🎷', '🎺', '🎸', '🪕', '🎻', '📚', '📖', '📕', '📗', '📘', '📙', '📓', '📔', '📒', '📃', '📜', '📄', '📰', '🗞️', '🔖', '🏷️', '✉️', '📧', '📨', '📩', '📤', '📥', '📫', '📪', '📬', '📭', '📮', '🗳️', '✏️', '✒️', '🖋️', '🖊️', '🖌️', '🖍️', '📝', '💼', '📁', '📂', '🗂️', '📅', '📆', '🗒️', '🗓️', '📇', '📈', '📉', '📊', '📋', '📌', '📍', '📎', '🖇️', '📏', '📐', '✂️', '🗃️', '🗄️', '🗑️', '🔒', '🔓', '🔏', '🔐', '🔑', '🗝️']
}

const form = reactive({
  name: '',
  icon: '',
  sort: 0
})

const rules: FormRules = {
  name: [
    { required: true, message: '请输入分类名称', trigger: 'blur' },
    { min: 1, max: 50, message: '分类名称长度在 1 到 50 个字符', trigger: 'blur' }
  ]
}

// 选择表情
function selectEmoji(emoji: string) {
  form.icon = emoji
  showEmojiPicker.value = false
}

// 点击外部关闭表情选择器
function handleClickOutside(e: MouseEvent) {
  const target = e.target as HTMLElement
  if (!target.closest('.emoji-selector')) {
    showEmojiPicker.value = false
  }
}

onMounted(() => {
  fetchCategories()
  document.addEventListener('click', handleClickOutside)
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})

async function fetchCategories() {
  loading.value = true
  try {
    const res = await getCategoryList({ page: currentPage.value, per_page: pageSize })
    categories.value = res.data || []
    total.value = res.total || 0
  } catch (e: any) {
    ElMessage.error(e.message || '获取分类列表失败')
  } finally {
    loading.value = false
  }
}

function handleCreate() {
  isEdit.value = false
  editingId.value = ''
  resetForm()
  dialogVisible.value = true
}

function handleEdit(row: Category) {
  isEdit.value = true
  editingId.value = row.id
  form.name = row.name
  form.icon = row.icon || ''
  form.sort = row.sort || 0
  dialogVisible.value = true
}

async function handleDelete(row: Category) {
  try {
    await deleteCategory(row.id)
    ElMessage.success('删除成功')
    fetchCategories()
  } catch (e: any) {
    ElMessage.error(e.message || '删除失败')
  }
}

async function handleSubmit() {
  if (!formRef.value) return
  
  await formRef.value.validate(async (valid) => {
    if (!valid) return
    
    submitting.value = true
    try {
      if (isEdit.value) {
        await updateCategory(editingId.value, {
          name: form.name,
          icon: form.icon || undefined,
          sort: form.sort
        })
        ElMessage.success('更新成功')
      } else {
        await createCategory({
          name: form.name,
          icon: form.icon || undefined,
          sort: form.sort
        })
        ElMessage.success('创建成功')
      }
      dialogVisible.value = false
      fetchCategories()
    } catch (e: any) {
      ElMessage.error(e.message || (isEdit.value ? '更新失败' : '创建失败'))
    } finally {
      submitting.value = false
    }
  })
}

function resetForm() {
  form.name = ''
  form.icon = ''
  form.sort = 0
  showEmojiPicker.value = false
  formRef.value?.resetFields()
}
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.pagination-wrapper {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

.no-icon {
  color: #999;
}

.emoji-icon {
  font-size: 28px;
  line-height: 40px;
}

.emoji-selector {
  position: relative;
  display: flex;
  align-items: center;
}

.selected-emoji {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 200px;
  height: 40px;
  padding: 0 12px;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  cursor: pointer;
  background: #fff;
}

.selected-emoji:hover {
  border-color: #409eff;
}

.emoji-preview {
  font-size: 24px;
}

.emoji-placeholder {
  color: #999;
  font-size: 14px;
}

.emoji-picker {
  position: absolute;
  top: 44px;
  left: 0;
  z-index: 100;
  width: 360px;
  max-height: 300px;
  overflow-y: auto;
  background: #fff;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  padding: 8px;
}

.emoji-category {
  margin-bottom: 12px;
}

.emoji-category-title {
  font-size: 12px;
  color: #909399;
  margin-bottom: 8px;
  padding-left: 4px;
}

.emoji-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}

.emoji-item {
  width: 32px;
  height: 32px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 20px;
  cursor: pointer;
  border-radius: 4px;
  transition: background-color 0.2s;
}

.emoji-item:hover {
  background-color: #f5f7fa;
}

.emoji-item.active {
  background-color: #ecf5ff;
  outline: 2px solid #409eff;
}

.form-tip {
  font-size: 12px;
  color: #999;
  margin-top: 4px;
}
</style>
