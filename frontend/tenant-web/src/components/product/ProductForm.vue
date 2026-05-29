<template>
  <el-dialog
    v-model="visible"
    :title="isEdit ? '编辑商品' : '添加商品'"
    width="900px"
    :close-on-click-modal="false"
    @close="handleClose"
  >
    <el-form
      ref="formRef"
      :model="formData"
      :rules="rules"
      label-width="100px"
      v-loading="loading"
    >
      <el-tabs v-model="activeTab">
        <!-- 基本信息 -->
        <el-tab-pane label="基本信息" name="basic">
          <el-form-item label="商品名称" prop="name">
            <el-input v-model="formData.name" placeholder="请输入商品名称" maxlength="100" show-word-limit />
          </el-form-item>

          <el-form-item label="商品分类" prop="category_id">
            <el-select v-model="formData.category_id" placeholder="请选择分类" clearable filterable style="width: 100%">
              <el-option v-for="cat in categories" :key="cat.id" :label="cat.name" :value="cat.id" />
            </el-select>
          </el-form-item>

          <el-form-item label="商品品牌" prop="brand_id">
            <el-select v-model="formData.brand_id" placeholder="请选择品牌" clearable filterable style="width: 100%">
              <el-option v-for="brand in brands" :key="brand.id" :label="brand.name" :value="brand.id" />
            </el-select>
          </el-form-item>

          <el-form-item label="商品标签" prop="labels">
            <el-select v-model="formData.labels" placeholder="请选择标签" multiple clearable filterable style="width: 100%">
              <el-option v-for="label in productLabels" :key="label.id" :label="label.name" :value="label.id" />
            </el-select>
          </el-form-item>

          <el-row :gutter="20">
            <el-col :span="12">
              <el-form-item label="销售价格" prop="price">
                <el-input-number v-model="formData.price" :min="0" :precision="2" :step="1" style="width: 100%" />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="原价" prop="original_price">
                <el-input-number v-model="formData.original_price" :min="0" :precision="2" :step="1" style="width: 100%" />
              </el-form-item>
            </el-col>
          </el-row>

          <el-row :gutter="20">
            <el-col :span="12">
              <el-form-item label="库存" prop="stock">
                <el-input-number v-model="formData.stock" :min="0" :step="1" style="width: 100%" />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="排序" prop="sort">
                <el-input-number v-model="formData.sort" :min="0" :step="1" style="width: 100%" />
              </el-form-item>
            </el-col>
          </el-row>
        </el-tab-pane>

        <!-- 商品图片 -->
        <el-tab-pane label="商品图片" name="images">
          <el-form-item label="商品主图" prop="main_image">
            <div class="image-upload-container">
              <el-upload
                class="main-image-uploader"
                :show-file-list="false"
                :http-request="handleMainImageUpload"
                accept="image/*"
              >
                <img v-if="formData.main_image" :src="formData.main_image" class="uploaded-image" />
                <el-icon v-else class="upload-icon"><Plus /></el-icon>
              </el-upload>
              <div class="upload-tip">建议尺寸：800x800像素，支持jpg、png格式</div>
            </div>
          </el-form-item>

          <el-form-item label="轮播图片" prop="images">
            <div class="carousel-upload-container">
              <el-upload
                class="carousel-uploader"
                :file-list="carouselFileList"
                :http-request="handleCarouselImageUpload"
                :on-remove="handleCarouselImageRemove"
                list-type="picture-card"
                accept="image/*"
                :limit="9"
              >
                <el-icon><Plus /></el-icon>
              </el-upload>
              <div class="upload-tip">最多上传9张，建议尺寸：800x800像素</div>
            </div>
          </el-form-item>

          <el-form-item label="商品视频" prop="video">
            <el-input v-model="formData.video" placeholder="请输入视频链接或上传视频">
              <template #append>
                <el-upload
                  :show-file-list="false"
                  :http-request="handleVideoUpload"
                  accept="video/*"
                >
                  <el-button>上传视频</el-button>
                </el-upload>
              </template>
            </el-input>
          </el-form-item>
        </el-tab-pane>

        <!-- 商品详情 -->
        <el-tab-pane label="商品详情" name="description">
          <el-form-item label="商品详情" prop="description">
            <div class="rich-editor-container">
              <div class="editor-toolbar">
                <div class="editor-toolbar-actions">
                  <el-upload
                    class="toolbar-upload"
                    :show-file-list="false"
                    :http-request="handleDescriptionImageUpload"
                    accept="image/*"
                  >
                    <el-button size="small" :icon="Upload">上传图片</el-button>
                  </el-upload>
                  <el-button size="small" :icon="Picture" @click="openDescriptionImagePicker">素材选择</el-button>
                  <el-divider direction="vertical" />
                  <el-button-group>
                    <el-button size="small" :icon="EditPen" @click="formatBold">加粗</el-button>
                    <el-button size="small" :icon="MagicStick" @click="formatItalic">斜体</el-button>
                  </el-button-group>
                </div>
              </div>
              <el-input
                ref="descriptionInputRef"
                v-model="formData.description"
                type="textarea"
                :rows="15"
                placeholder="请输入商品详情，支持HTML格式"
              />
              <div class="editor-tip">支持HTML格式，可直接粘贴富文本内容</div>
            </div>
          </el-form-item>
        </el-tab-pane>

        <!-- 商品规格 -->
        <el-tab-pane label="商品规格" name="sku">
          <SkuEditor
            ref="skuEditorRef"
            v-model="formData.skus"
            :initial-specs="formData.specs"
            @specs-change="handleSpecsChange"
          />
        </el-tab-pane>

        <!-- 其他设置 -->
        <el-tab-pane label="其他设置" name="settings">
          <!-- 物流信息 -->
          <el-divider content-position="left">物流信息</el-divider>
          
          <el-form-item label="配送方式">
            <el-checkbox v-model="formData.delivery_enabled" disabled>快递邮寄</el-checkbox>
          </el-form-item>

          <el-form-item label="快递运费" v-if="!formData.is_virtual">
            <el-radio-group v-model="formData.freight_type">
              <el-radio value="unified">
                统一运费
                <el-input-number
                  v-if="formData.freight_type === 'unified'"
                  v-model="formData.unified_freight"
                  :min="0"
                  :precision="2"
                  :step="1"
                  size="small"
                  style="width: 120px; margin-left: 10px"
                />
                <span v-if="formData.freight_type === 'unified'" style="margin-left: 5px">元</span>
              </el-radio>
              <el-radio value="template" style="margin-left: 30px">
                运费模板
                <el-select
                  v-if="formData.freight_type === 'template'"
                  v-model="formData.freight_tpl_id"
                  placeholder="请选择运费模板"
                  clearable
                  size="small"
                  style="width: 200px; margin-left: 10px"
                >
                  <el-option
                    v-for="tpl in freightTemplates"
                    :key="tpl.id"
                    :label="tpl.name"
                    :value="tpl.id"
                  />
                </el-select>
                <el-button
                  v-if="formData.freight_type === 'template'"
                  type="primary"
                  link
                  size="small"
                  style="margin-left: 10px"
                  @click="goToFreightSettings"
                >
                  去设置
                </el-button>
                <el-button
                  v-if="formData.freight_type === 'template'"
                  type="primary"
                  link
                  size="small"
                  @click="refreshFreightTemplates"
                >
                  刷新
                </el-button>
              </el-radio>
            </el-radio-group>
          </el-form-item>

          <el-divider content-position="left">购买限制</el-divider>

          <el-row :gutter="20">
            <el-col :span="12">
              <el-form-item label="限购数量" prop="limit_buy">
                <el-input-number v-model="formData.limit_buy" :min="0" :step="1" style="width: 100%" />
                <div class="form-tip">0表示不限购</div>
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="起购数量" prop="min_buy">
                <el-input-number v-model="formData.min_buy" :min="1" :step="1" style="width: 100%" />
              </el-form-item>
            </el-col>
          </el-row>

          <el-divider content-position="left">推荐设置</el-divider>

          <el-form-item label="推荐设置">
            <el-checkbox v-model="formData.is_hot">热卖</el-checkbox>
            <el-checkbox v-model="formData.is_new">新品</el-checkbox>
            <el-checkbox v-model="formData.is_best">精品</el-checkbox>
            <el-checkbox v-model="formData.is_recommend">推荐</el-checkbox>
          </el-form-item>

          <el-form-item label="显示库存">
            <el-switch v-model="formData.show_stock" />
          </el-form-item>

          <el-divider content-position="left">虚拟商品</el-divider>

          <el-form-item label="虚拟商品">
            <el-switch v-model="formData.is_virtual" />
          </el-form-item>

          <el-form-item v-if="formData.is_virtual" label="虚拟字段">
            <el-select v-model="formData.virtual_fields" multiple placeholder="选择用户需要填写的字段" style="width: 100%">
              <el-option label="手机号" value="phone" />
              <el-option label="邮箱" value="email" />
              <el-option label="游戏账号" value="game_account" />
              <el-option label="充值账号" value="recharge_account" />
            </el-select>
          </el-form-item>
        </el-tab-pane>

        <!-- 分佣设置 -->
        <el-tab-pane label="分佣设置" name="commission">
          <el-alert
            title="商品独立分佣说明"
            type="info"
            :closable="false"
            style="margin-bottom: 20px"
          >
            启用后，该商品将使用独立的分佣比例，优先级高于系统默认分佣设置。
          </el-alert>

          <el-form-item label="启用独立分佣">
            <el-switch v-model="commissionData.enabled" />
          </el-form-item>

          <template v-if="commissionData.enabled">
            <el-row :gutter="20">
              <el-col :span="12">
                <el-form-item label="一级分佣比例">
                  <el-input-number
                    v-model="commissionData.first_rate"
                    :min="0"
                    :max="100"
                    :precision="2"
                    :step="1"
                    style="width: 100%"
                  />
                  <div class="form-tip">直接推荐人获得的佣金比例(%)</div>
                </el-form-item>
              </el-col>
              <el-col :span="12">
                <el-form-item label="二级分佣比例">
                  <el-input-number
                    v-model="commissionData.second_rate"
                    :min="0"
                    :max="100"
                    :precision="2"
                    :step="1"
                    style="width: 100%"
                  />
                  <div class="form-tip">间接推荐人获得的佣金比例(%)</div>
                </el-form-item>
              </el-col>
            </el-row>
          </template>

          <el-alert
            v-if="!commissionData.enabled"
            title="当前使用系统默认分佣设置"
            type="warning"
            :closable="false"
          />
        </el-tab-pane>
      </el-tabs>
    </el-form>

    <template #footer>
      <el-button @click="handleClose">取消</el-button>
      <el-button type="primary" @click="handleSubmit" :loading="submitting">
        {{ isEdit ? '保存' : '创建' }}
      </el-button>
    </template>
  </el-dialog>

  <ImagePicker
    v-model:visible="descriptionImagePickerVisible"
    category="product"
    @select="handleDescriptionMaterialSelect"
  />
</template>


<script setup lang="ts">
import { ref, reactive, computed, watch, onMounted, nextTick } from 'vue'
import { ElMessage } from 'element-plus'
import { EditPen, MagicStick, Picture, Plus, Upload } from '@element-plus/icons-vue'
import type { FormInstance, FormRules, UploadRequestOptions, UploadFile } from 'element-plus'
import {
  type Category,
  type Brand,
  type ProductLabel,
  type CreateProductRequest,
  type UpdateProductRequest,
  getProduct,
  createProduct,
  updateProduct,
  getAllCategories,
  getAllBrands,
  getAllProductLabels,
  uploadImage,
  getProductCommission,
  updateProductCommission
} from '@/api/product'
import { type FreightTemplate, getAllFreightTemplates } from '@/api/freight'
import { createAttachment } from '@/api/attachment'
import ImagePicker from '@/components/common/ImagePicker.vue'
import SkuEditor from './SkuEditor.vue'
import type { SpecItem, SkuItem } from './SkuEditor.vue'
import { buildProductDetailImageHtml, insertHtmlAtSelection } from './productDetailHtml'

// Props
const props = defineProps<{
  modelValue: boolean
  productId?: string
}>()

// Emits
const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'success'): void
}>()

// Computed
const visible = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})

const isEdit = computed(() => !!props.productId)

// Refs
const formRef = ref<FormInstance>()
const skuEditorRef = ref<InstanceType<typeof SkuEditor>>()
const activeTab = ref('basic')
const loading = ref(false)
const submitting = ref(false)
const descriptionImagePickerVisible = ref(false)
const descriptionInputRef = ref<{
  textarea?: HTMLTextAreaElement | { value?: HTMLTextAreaElement }
}>()

// Data
const categories = ref<Category[]>([])
const brands = ref<Brand[]>([])
const productLabels = ref<ProductLabel[]>([])
const freightTemplates = ref<FreightTemplate[]>([])
const carouselFileList = ref<UploadFile[]>([])
// Form data
const defaultFormData = {
  name: '',
  description: '',
  main_image: '',
  images: [] as string[],
  video: '',
  price: 0,
  original_price: 0,
  stock: 0,
  category_id: '',
  brand_id: '',
  labels: [] as string[],
  is_virtual: false,
  virtual_fields: [] as string[],
  limit_buy: 0,
  min_buy: 1,
  sort: 0,
  is_hot: false,
  is_new: false,
  is_best: false,
  is_recommend: false,
  show_stock: true,
  delivery_enabled: true,
  freight_type: 'unified' as 'unified' | 'template',
  unified_freight: 0,
  freight_tpl_id: '',
  specs: [] as SpecItem[],
  skus: [] as SkuItem[]
}

const formData = reactive({ ...defaultFormData })

// Commission data
const commissionData = reactive({
  enabled: false,
  first_rate: 0,
  second_rate: 0
})

// Validation rules
const rules: FormRules = {
  name: [
    { required: true, message: '请输入商品名称', trigger: 'blur' },
    { min: 2, max: 100, message: '商品名称长度在2-100个字符', trigger: 'blur' }
  ],
  price: [
    { required: true, message: '请输入销售价格', trigger: 'blur' },
    { type: 'number', min: 0.01, message: '价格必须大于0', trigger: 'blur' }
  ],
  stock: [
    { type: 'number', min: 0, message: '库存不能为负数', trigger: 'blur' }
  ]
}

// Load options data (categories, brands, labels for dropdowns)
async function loadOptions() {
  try {
    const [catRes, brandRes, labelRes, freightRes] = await Promise.all([
      getAllCategories(),
      getAllBrands(),
      getAllProductLabels(),
      getAllFreightTemplates()
    ])
    categories.value = catRes || []
    brands.value = brandRes || []
    productLabels.value = labelRes || []
    freightTemplates.value = freightRes || []
  } catch (error) {
    console.error('Failed to load options:', error)
  }
}

// Refresh freight templates
async function refreshFreightTemplates() {
  try {
    freightTemplates.value = await getAllFreightTemplates() || []
    ElMessage.success('运费模板已刷新')
  } catch {
    ElMessage.error('刷新运费模板失败')
  }
}

// Go to freight settings page
function goToFreightSettings() {
  window.open('/logistics/freight', '_blank')
}

// Load product data for editing
async function loadProduct() {
  if (!props.productId) return
  
  loading.value = true
  try {
    const product = await getProduct(props.productId)
    // Extract specs from SKUs if available
    const extractedSpecs: SpecItem[] = []
    if (product.skus && product.skus.length > 0) {
      const specMap = new Map<string, Set<string>>()
      product.skus.forEach(sku => {
        if (sku.spec_values) {
          Object.entries(sku.spec_values).forEach(([key, value]) => {
            if (!specMap.has(key)) {
              specMap.set(key, new Set())
            }
            specMap.get(key)!.add(value)
          })
        }
      })
      specMap.forEach((values, name) => {
        extractedSpecs.push({ name, values: Array.from(values) })
      })
    }

    Object.assign(formData, {
      name: product.name || '',
      description: product.description || '',
      main_image: product.main_image || '',
      images: product.images || [],
      video: product.video || '',
      price: product.price || 0,
      original_price: product.original_price || 0,
      stock: product.stock || 0,
      category_id: product.category_id || '',
      brand_id: product.brand_id || '',
      labels: product.labels || [],
      is_virtual: product.is_virtual || false,
      virtual_fields: product.virtual_fields || [],
      limit_buy: product.limit_buy || 0,
      min_buy: product.min_buy || 1,
      sort: product.sort || 0,
      is_hot: product.is_hot || false,
      is_new: product.is_new || false,
      is_best: product.is_best || false,
      is_recommend: product.is_recommend || false,
      show_stock: product.show_stock !== false,
      delivery_enabled: true,
      freight_type: product.freight_type || 'unified',
      unified_freight: product.unified_freight || 0,
      freight_tpl_id: product.freight_tpl_id || '',
      specs: extractedSpecs,
      skus: product.skus?.map(sku => ({
        id: sku.id,
        sku_code: sku.sku_code,
        spec_values: sku.spec_values || {},
        price: sku.price || 0,
        stock: sku.stock || 0
      })) || []
    })
    
    // Update carousel file list for display
    carouselFileList.value = (product.images || []).map((url, index) => ({
      name: `image-${index}`,
      url,
      uid: index
    })) as UploadFile[]

    // Load commission data
    try {
      const commission = await getProductCommission(props.productId)
      commissionData.enabled = commission.enabled || false
      commissionData.first_rate = commission.first_rate || 0
      commissionData.second_rate = commission.second_rate || 0
    } catch (err) {
      console.error('Failed to load commission data:', err)
    }
  } catch (error) {
    ElMessage.error('加载商品信息失败')
    console.error('Failed to load product:', error)
  } finally {
    loading.value = false
  }
}

// Image upload handlers
async function handleMainImageUpload(options: UploadRequestOptions) {
  try {
    const res = await uploadImage(options.file as File)
    formData.main_image = res.url
    ElMessage.success('主图上传成功')
  } catch (error) {
    ElMessage.error('主图上传失败')
    console.error('Upload failed:', error)
  }
}

async function handleCarouselImageUpload(options: UploadRequestOptions) {
  try {
    const res = await uploadImage(options.file as File)
    formData.images.push(res.url)
    carouselFileList.value.push({
      name: options.file.name,
      url: res.url,
      uid: Date.now()
    } as UploadFile)
    ElMessage.success('图片上传成功')
  } catch (error) {
    ElMessage.error('图片上传失败')
    console.error('Upload failed:', error)
  }
}

function handleCarouselImageRemove(file: UploadFile) {
  const index = formData.images.findIndex(url => url === file.url)
  if (index > -1) {
    formData.images.splice(index, 1)
  }
}

async function handleVideoUpload(options: UploadRequestOptions) {
  try {
    const res = await uploadImage(options.file as File) // Reuse upload API
    formData.video = res.url
    ElMessage.success('视频上传成功')
  } catch (error) {
    ElMessage.error('视频上传失败')
    console.error('Upload failed:', error)
  }
}

// Handle specs change from SkuEditor
function handleSpecsChange(specs: SpecItem[]) {
  formData.specs = specs
}

// Rich editor helpers
function getDescriptionTextarea(): HTMLTextAreaElement | undefined {
  const textarea = descriptionInputRef.value?.textarea
  if (!textarea) return undefined

  return textarea instanceof HTMLTextAreaElement ? textarea : textarea.value
}

function getDescriptionSelection() {
  const textarea = getDescriptionTextarea()
  return {
    start: textarea?.selectionStart ?? formData.description.length,
    end: textarea?.selectionEnd ?? formData.description.length
  }
}

async function focusDescriptionAt(position: number) {
  await nextTick()
  const textarea = getDescriptionTextarea()
  if (!textarea) return

  textarea.focus()
  textarea.setSelectionRange(position, position)
}

function insertDescriptionHtml(html: string) {
  const { start, end } = getDescriptionSelection()
  formData.description = insertHtmlAtSelection(formData.description, html, start, end)
  focusDescriptionAt(start + html.length)
}

function insertDescriptionImage(url: string) {
  insertDescriptionHtml(buildProductDetailImageHtml(url))
}

function openDescriptionImagePicker() {
  descriptionImagePickerVisible.value = true
}

function handleDescriptionMaterialSelect(url: string) {
  insertDescriptionImage(url)
  ElMessage.success('已插入素材图片')
}

async function handleDescriptionImageUpload(options: UploadRequestOptions) {
  const file = options.file as File

  try {
    const res = await uploadImage(file, 'product')
    insertDescriptionImage(res.url)

    try {
      await createAttachment({
        name: file.name,
        url: res.url,
        file_size: file.size,
        mime_type: file.type
      })
      ElMessage.success('详情图片已上传并插入')
    } catch (error) {
      ElMessage.warning('图片已上传并插入，保存到素材库失败')
      console.error('Failed to create attachment:', error)
    }
  } catch (error) {
    ElMessage.error('详情图片上传失败')
    console.error('Description image upload failed:', error)
  }
}

function wrapSelectedDescription(tagName: 'strong' | 'em') {
  const { start, end } = getDescriptionSelection()
  if (start === end) {
    ElMessage.info('请先选中需要格式化的文本')
    return
  }

  const selected = formData.description.slice(start, end)
  const html = `<${tagName}>${selected}</${tagName}>`
  formData.description = insertHtmlAtSelection(formData.description, html, start, end)
  focusDescriptionAt(start + html.length)
}

function formatBold() {
  wrapSelectedDescription('strong')
}

function formatItalic() {
  wrapSelectedDescription('em')
}

// Form submission
async function handleSubmit() {
  if (!formRef.value) return
  
  await formRef.value.validate(async (valid) => {
    if (!valid) {
      ElMessage.warning('请检查表单填写是否正确')
      return
    }
    
    submitting.value = true
    try {
      // Get SKU data from editor
      const skuData = formData.skus.length > 0 ? formData.skus.map(sku => ({
        id: sku.id,
        sku_code: sku.sku_code,
        spec_values: sku.spec_values,
        price: sku.price,
        stock: sku.stock
      })) : undefined

      if (isEdit.value && props.productId) {
        const updateData: UpdateProductRequest = {
          name: formData.name,
          description: formData.description,
          main_image: formData.main_image,
          images: formData.images,
          video: formData.video,
          price: formData.price,
          original_price: formData.original_price,
          stock: formData.stock,
          category_id: formData.category_id || undefined,
          brand_id: formData.brand_id || undefined,
          labels: formData.labels,
          is_virtual: formData.is_virtual,
          virtual_fields: formData.virtual_fields,
          limit_buy: formData.limit_buy,
          min_buy: formData.min_buy,
          sort: formData.sort,
          is_hot: formData.is_hot,
          is_new: formData.is_new,
          is_best: formData.is_best,
          is_recommend: formData.is_recommend,
          show_stock: formData.show_stock,
          freight_type: formData.freight_type,
          unified_freight: formData.freight_type === 'unified' ? formData.unified_freight : 0,
          freight_tpl_id: formData.freight_type === 'template' ? formData.freight_tpl_id : undefined,
          skus: skuData
        }
        await updateProduct(props.productId, updateData)
        
        // Save commission data
        await updateProductCommission(props.productId, {
          enabled: commissionData.enabled,
          first_rate: commissionData.first_rate,
          second_rate: commissionData.second_rate
        })
        
        ElMessage.success('商品更新成功')
      } else {
        const createData: CreateProductRequest = {
          name: formData.name,
          description: formData.description,
          main_image: formData.main_image,
          images: formData.images,
          video: formData.video,
          price: formData.price,
          original_price: formData.original_price,
          stock: formData.stock,
          category_id: formData.category_id || undefined,
          brand_id: formData.brand_id || undefined,
          labels: formData.labels,
          is_virtual: formData.is_virtual,
          virtual_fields: formData.virtual_fields,
          limit_buy: formData.limit_buy,
          min_buy: formData.min_buy,
          sort: formData.sort,
          is_hot: formData.is_hot,
          is_new: formData.is_new,
          is_best: formData.is_best,
          is_recommend: formData.is_recommend,
          show_stock: formData.show_stock,
          freight_type: formData.freight_type,
          unified_freight: formData.freight_type === 'unified' ? formData.unified_freight : 0,
          freight_tpl_id: formData.freight_type === 'template' ? formData.freight_tpl_id : undefined,
          skus: skuData
        }
        await createProduct(createData)
        ElMessage.success('商品创建成功')
      }
      
      emit('success')
      handleClose()
    } catch (error) {
      ElMessage.error(isEdit.value ? '商品更新失败' : '商品创建失败')
      console.error('Submit failed:', error)
    } finally {
      submitting.value = false
    }
  })
}

// Close handler
function handleClose() {
  visible.value = false
  resetForm()
}

// Reset form
function resetForm() {
  Object.assign(formData, defaultFormData)
  formData.images = []
  formData.labels = []
  formData.virtual_fields = []
  formData.specs = []
  formData.skus = []
  formData.freight_type = 'unified'
  formData.unified_freight = 0
  formData.freight_tpl_id = ''
  carouselFileList.value = []
  activeTab.value = 'basic'
  formRef.value?.resetFields()
  
  // Reset commission data
  commissionData.enabled = false
  commissionData.first_rate = 0
  commissionData.second_rate = 0
}

// Watch for dialog open
watch(() => props.modelValue, (val) => {
  if (val) {
    loadOptions()
    if (props.productId) {
      loadProduct()
    }
  }
})

// Initialize
onMounted(() => {
  loadOptions()
})
</script>


<style scoped>
.image-upload-container {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.main-image-uploader {
  width: 148px;
  height: 148px;
  border: 1px dashed #d9d9d9;
  border-radius: 6px;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  transition: border-color 0.3s;
}

.main-image-uploader:hover {
  border-color: #409eff;
}

.uploaded-image {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.upload-icon {
  font-size: 28px;
  color: #8c939d;
}

.upload-tip {
  font-size: 12px;
  color: #909399;
}

.carousel-upload-container {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.carousel-uploader :deep(.el-upload-list--picture-card .el-upload-list__item) {
  width: 100px;
  height: 100px;
}

.carousel-uploader :deep(.el-upload--picture-card) {
  width: 100px;
  height: 100px;
}

.rich-editor-container {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.editor-toolbar {
  padding: 8px;
  background: #f5f7fa;
  border-radius: 4px;
}

.editor-toolbar-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.toolbar-upload {
  display: inline-flex;
}

.editor-tip {
  font-size: 12px;
  color: #909399;
}

.form-tip {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
}
</style>
