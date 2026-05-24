<template>
  <view class="address-edit">
    <!-- Loading State -->
    <view v-if="loading" class="loading-container">
      <view class="loading-spinner"></view>
      <text class="loading-text">加载中...</text>
    </view>

    <template v-else>
      <!-- Form -->
      <view class="form-section">
        <view class="form-item">
          <text class="label required">收货人</text>
          <input 
            class="input" 
            v-model="form.name" 
            placeholder="请输入收货人姓名" 
            maxlength="20"
          />
        </view>
        
        <view class="form-item">
          <text class="label required">手机号</text>
          <input 
            class="input" 
            v-model="form.phone" 
            type="number" 
            placeholder="请输入手机号" 
            maxlength="11"
          />
        </view>
        
        <view class="form-item" @click="openRegionPicker">
          <text class="label required">所在地区</text>
          <view class="picker-value" :class="{ placeholder: !hasRegion }">
            <text>{{ regionText || '请选择省市区' }}</text>
            <text class="arrow">›</text>
          </view>
        </view>
        
        <view class="form-item textarea-item">
          <text class="label required">详细地址</text>
          <textarea 
            class="textarea" 
            v-model="form.detail" 
            placeholder="请输入详细地址，如街道、门牌号等"
            maxlength="200"
            :auto-height="true"
          />
        </view>
      </view>

      <!-- Default Switch -->
      <view class="switch-section">
        <view class="switch-item">
          <text class="switch-label">设为默认地址</text>
          <switch 
            :checked="form.isDefault" 
            @change="handleDefaultChange" 
            color="#FF6B35"
          />
        </view>
        <text class="switch-tip">每次下单时会默认使用该地址</text>
      </view>

      <!-- Save Button -->
      <view class="save-btn" :class="{ disabled: saving }" @click="saveAddress">
        {{ saving ? '保存中...' : '保存地址' }}
      </view>

      <!-- Delete Button (for edit mode) -->
      <view class="delete-btn" v-if="addressId" @click="confirmDelete">
        删除地址
      </view>
    </template>

    <!-- Region Picker Popup -->
    <view class="region-popup" v-if="showRegionPicker" @click="closeRegionPicker">
      <view class="region-popup-content" @click.stop>
        <view class="popup-header">
          <text class="popup-cancel" @click="closeRegionPicker">取消</text>
          <text class="popup-title">选择地区</text>
          <text class="popup-confirm" @click="confirmRegion">确定</text>
        </view>
        <picker-view 
          class="picker-view" 
          :value="pickerValue" 
          @change="onPickerChange"
        >
          <picker-view-column>
            <view class="picker-item" v-for="item in provinces" :key="item.code">
              {{ item.name }}
            </view>
          </picker-view-column>
          <picker-view-column>
            <view class="picker-item" v-for="item in cities" :key="item.code">
              {{ item.name }}
            </view>
          </picker-view-column>
          <picker-view-column>
            <view class="picker-item" v-for="item in districts" :key="item.code">
              {{ item.name }}
            </view>
          </picker-view-column>
        </picker-view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { addAddress, updateAddress, getAddressList, deleteAddress } from '../../../api'
import { regionData } from './region-data'

// Types
interface RegionItem {
  code: string
  name: string
  children?: RegionItem[]
}

interface AddressForm {
  name: string
  phone: string
  province: string
  provinceCode: string
  city: string
  cityCode: string
  district: string
  districtCode: string
  detail: string
  isDefault: boolean
}

// State
const loading = ref(false)
const saving = ref(false)
const addressId = ref('')
const showRegionPicker = ref(false)
const pickerValue = ref([0, 0, 0])
const tempPickerValue = ref([0, 0, 0])

const form = ref<AddressForm>({
  name: '',
  phone: '',
  province: '',
  provinceCode: '',
  city: '',
  cityCode: '',
  district: '',
  districtCode: '',
  detail: '',
  isDefault: false
})

// Computed
const provinces = computed<RegionItem[]>(() => regionData)

const cities = computed<RegionItem[]>(() => {
  const provinceIndex = tempPickerValue.value[0]
  return provinces.value[provinceIndex]?.children || []
})

const districts = computed<RegionItem[]>(() => {
  const cityIndex = tempPickerValue.value[1]
  return cities.value[cityIndex]?.children || []
})

const hasRegion = computed(() => {
  return form.value.province && form.value.city && form.value.district
})

const regionText = computed(() => {
  if (!hasRegion.value) return ''
  return `${form.value.province} ${form.value.city} ${form.value.district}`
})

// Initialize
onMounted(async () => {
  const pages = getCurrentPages()
  const currentPage = pages[pages.length - 1] as any
  addressId.value = currentPage.options?.id || ''
  
  if (addressId.value) {
    await loadAddressDetail()
  }
})

// Load address detail for editing
const loadAddressDetail = async () => {
  loading.value = true
  try {
    const res = await getAddressList()
    const list = res?.data || res?.list || res || []
    const address = list.find((a: any) => a.id === addressId.value)
    
    if (address) {
      form.value = {
        name: address.name || '',
        phone: address.phone || '',
        province: address.province || '',
        provinceCode: address.province_code || address.provinceCode || '',
        city: address.city || '',
        cityCode: address.city_code || address.cityCode || '',
        district: address.district || '',
        districtCode: address.district_code || address.districtCode || '',
        detail: address.detail || '',
        isDefault: address.isDefault || address.is_default || false
      }
      
      // Set picker value based on existing region
      initPickerValue()
    }
  } catch (e) {
    console.error('Failed to load address:', e)
    uni.showToast({ title: '加载失败', icon: 'none' })
  } finally {
    loading.value = false
  }
}

// Initialize picker value from form data
const initPickerValue = () => {
  const provinceIndex = provinces.value.findIndex(p => p.name === form.value.province)
  if (provinceIndex >= 0) {
    tempPickerValue.value[0] = provinceIndex
    const cityList = provinces.value[provinceIndex]?.children || []
    const cityIndex = cityList.findIndex(c => c.name === form.value.city)
    if (cityIndex >= 0) {
      tempPickerValue.value[1] = cityIndex
      const districtList = cityList[cityIndex]?.children || []
      const districtIndex = districtList.findIndex(d => d.name === form.value.district)
      if (districtIndex >= 0) {
        tempPickerValue.value[2] = districtIndex
      }
    }
  }
  pickerValue.value = [...tempPickerValue.value]
}

// Open region picker
const openRegionPicker = () => {
  tempPickerValue.value = [...pickerValue.value]
  showRegionPicker.value = true
}

// Close region picker
const closeRegionPicker = () => {
  showRegionPicker.value = false
}

// Handle picker change
const onPickerChange = (e: any) => {
  const values = e.detail.value
  
  // Reset child selections when parent changes
  if (values[0] !== tempPickerValue.value[0]) {
    values[1] = 0
    values[2] = 0
  } else if (values[1] !== tempPickerValue.value[1]) {
    values[2] = 0
  }
  
  tempPickerValue.value = values
}

// Confirm region selection
const confirmRegion = () => {
  const provinceIndex = tempPickerValue.value[0]
  const cityIndex = tempPickerValue.value[1]
  const districtIndex = tempPickerValue.value[2]
  
  const province = provinces.value[provinceIndex]
  const city = cities.value[cityIndex]
  const district = districts.value[districtIndex]
  
  if (province && city && district) {
    form.value.province = province.name
    form.value.provinceCode = province.code
    form.value.city = city.name
    form.value.cityCode = city.code
    form.value.district = district.name
    form.value.districtCode = district.code
    
    pickerValue.value = [...tempPickerValue.value]
  }
  
  showRegionPicker.value = false
}

// Validate form
const validateForm = (): boolean => {
  if (!form.value.name.trim()) {
    uni.showToast({ title: '请输入收货人姓名', icon: 'none' })
    return false
  }
  
  if (!/^1[3-9]\d{9}$/.test(form.value.phone)) {
    uni.showToast({ title: '请输入正确的手机号', icon: 'none' })
    return false
  }
  
  if (!hasRegion.value) {
    uni.showToast({ title: '请选择所在地区', icon: 'none' })
    return false
  }
  
  if (!form.value.detail.trim()) {
    uni.showToast({ title: '请输入详细地址', icon: 'none' })
    return false
  }
  
  if (form.value.detail.trim().length < 5) {
    uni.showToast({ title: '详细地址至少5个字符', icon: 'none' })
    return false
  }
  
  return true
}

// Save address
const saveAddress = async () => {
  if (saving.value) return
  if (!validateForm()) return
  
  saving.value = true
  
  try {
    const data = {
      name: form.value.name.trim(),
      phone: form.value.phone,
      province: form.value.province,
      province_code: form.value.provinceCode,
      city: form.value.city,
      city_code: form.value.cityCode,
      district: form.value.district,
      district_code: form.value.districtCode,
      detail: form.value.detail.trim(),
      isDefault: form.value.isDefault,
      is_default: form.value.isDefault
    }
    
    if (addressId.value) {
      await updateAddress(addressId.value, data)
    } else {
      await addAddress(data)
    }
    
    uni.showToast({ title: '保存成功', icon: 'success' })
    setTimeout(() => uni.navigateBack(), 1500)
  } catch (e: any) {
    console.error('Save address error:', e)
    uni.showToast({ title: e?.message || '保存失败', icon: 'none' })
  } finally {
    saving.value = false
  }
}

const handleDefaultChange = (event: any) => {
  form.value.isDefault = !!event?.detail?.value
}

// Confirm delete
const confirmDelete = () => {
  uni.showModal({
    title: '删除地址',
    content: '确定要删除该收货地址吗？',
    confirmColor: '#ff4d4f',
    success: async (res) => {
      if (res.confirm) {
        await deleteAddressItem()
      }
    }
  })
}

// Delete address
const deleteAddressItem = async () => {
  uni.showLoading({ title: '删除中...' })
  try {
    await deleteAddress(addressId.value)
    uni.hideLoading()
    uni.showToast({ title: '删除成功', icon: 'success' })
    setTimeout(() => uni.navigateBack(), 1500)
  } catch (e) {
    uni.hideLoading()
    uni.showToast({ title: '删除失败', icon: 'none' })
  }
}
</script>

<style scoped>
.address-edit {
  min-height: 100vh;
  background: #f5f5f5;
  padding: 20rpx;
  padding-bottom: 200rpx;
}

/* Loading */
.loading-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding-top: 200rpx;
}

.loading-spinner {
  width: 60rpx;
  height: 60rpx;
  border: 4rpx solid #f0f0f0;
  border-top-color: #ff6b35;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

.loading-text {
  color: #999;
  font-size: 28rpx;
  margin-top: 20rpx;
}

/* Form Section */
.form-section {
  background: #fff;
  border-radius: 16rpx;
  overflow: hidden;
}

.form-item {
  display: flex;
  align-items: center;
  padding: 28rpx 24rpx;
  border-bottom: 1rpx solid #f5f5f5;
}

.form-item:last-child {
  border-bottom: none;
}

.form-item .label {
  width: 160rpx;
  font-size: 28rpx;
  color: #333;
  flex-shrink: 0;
}

.form-item .label.required::before {
  content: '*';
  color: #ff4d4f;
  margin-right: 4rpx;
}

.form-item .input {
  flex: 1;
  font-size: 28rpx;
  color: #333;
}

.textarea-item {
  flex-direction: column;
  align-items: flex-start;
}

.textarea-item .label {
  margin-bottom: 16rpx;
}

.form-item .textarea {
  width: 100%;
  font-size: 28rpx;
  color: #333;
  min-height: 120rpx;
  line-height: 1.6;
}

.picker-value {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 28rpx;
  color: #333;
}

.picker-value.placeholder {
  color: #999;
}

.picker-value .arrow {
  color: #ccc;
  font-size: 32rpx;
}

/* Switch Section */
.switch-section {
  background: #fff;
  border-radius: 16rpx;
  margin-top: 20rpx;
  padding: 24rpx;
}

.switch-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.switch-label {
  font-size: 28rpx;
  color: #333;
}

.switch-tip {
  font-size: 24rpx;
  color: #999;
  margin-top: 12rpx;
}

/* Buttons */
.save-btn {
  margin-top: 60rpx;
  background: linear-gradient(135deg, #ff6b35, #ff8f5a);
  color: #fff;
  height: 88rpx;
  line-height: 88rpx;
  text-align: center;
  border-radius: 44rpx;
  font-size: 32rpx;
  font-weight: 500;
  box-shadow: 0 8rpx 24rpx rgba(255, 107, 53, 0.3);
}

.save-btn.disabled {
  background: #ccc;
  box-shadow: none;
}

.delete-btn {
  margin-top: 30rpx;
  background: #fff;
  color: #ff4d4f;
  height: 88rpx;
  line-height: 88rpx;
  text-align: center;
  border-radius: 44rpx;
  font-size: 32rpx;
  border: 1rpx solid #ff4d4f;
}

/* Region Picker Popup */
.region-popup {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  z-index: 1000;
  display: flex;
  align-items: flex-end;
}

.region-popup-content {
  background: #fff;
  width: 100%;
  border-radius: 24rpx 24rpx 0 0;
}

.popup-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 30rpx;
  border-bottom: 1rpx solid #f0f0f0;
}

.popup-title {
  font-size: 32rpx;
  font-weight: bold;
  color: #333;
}

.popup-cancel {
  font-size: 28rpx;
  color: #999;
}

.popup-confirm {
  font-size: 28rpx;
  color: #ff6b35;
  font-weight: 500;
}

.picker-view {
  height: 500rpx;
}

.picker-item {
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 28rpx;
  color: #333;
}
</style>
