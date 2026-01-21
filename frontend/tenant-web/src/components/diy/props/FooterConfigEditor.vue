<template>
  <el-form label-position="top" size="small" class="footer-config-editor">
    <!-- 启用开关 -->
    <div class="settings-group">
      <div class="group-title">基本设置</div>
      <el-form-item label="启用底部导航">
        <el-switch v-model="localConfig.enabled" />
      </el-form-item>
    </div>

    <template v-if="localConfig.enabled">
      <!-- 样式设置 -->
      <div class="settings-group">
        <div class="group-title">样式设置</div>
        <el-form-item label="背景颜色">
          <div class="color-picker-row">
            <el-color-picker 
              v-model="localConfig.backgroundColor" 
              :predefine="predefineColors"
            />
            <el-input 
              v-model="localConfig.backgroundColor" 
              placeholder="#ffffff" 
              style="flex: 1; margin-left: 8px"
            />
          </div>
        </el-form-item>
        
        <el-form-item label="选中颜色">
          <div class="color-picker-row">
            <el-color-picker 
              v-model="localConfig.activeColor" 
              :predefine="activeColors"
            />
            <el-input 
              v-model="localConfig.activeColor" 
              placeholder="#e93323" 
              style="flex: 1; margin-left: 8px"
            />
          </div>
        </el-form-item>
        
        <el-form-item label="未选中颜色">
          <div class="color-picker-row">
            <el-color-picker 
              v-model="localConfig.inactiveColor" 
              :predefine="inactiveColors"
            />
            <el-input 
              v-model="localConfig.inactiveColor" 
              placeholder="#999999" 
              style="flex: 1; margin-left: 8px"
            />
          </div>
        </el-form-item>
      </div>

      <!-- 菜单项配置 -->
      <div class="settings-group">
        <div class="group-title">
          菜单项配置
          <el-button 
            type="primary" 
            size="small" 
            text 
            @click="addMenuItem"
            :disabled="localConfig.items.length >= 5"
          >
            <el-icon><Plus /></el-icon> 添加
          </el-button>
        </div>
        
        <div class="menu-items">
          <div 
            v-for="(item, index) in localConfig.items" 
            :key="index" 
            class="menu-item"
          >
            <div class="item-header">
              <span class="item-index">{{ index + 1 }}</span>
              <el-button 
                type="danger" 
                size="small" 
                text 
                @click="removeMenuItem(index)"
                :disabled="localConfig.items.length <= 2"
              >
                <el-icon><Delete /></el-icon>
              </el-button>
            </div>
            
            <el-form-item label="图标">
              <el-select v-model="item.icon" placeholder="选择图标" style="width: 100%">
                <el-option 
                  v-for="icon in iconOptions" 
                  :key="icon.value" 
                  :label="icon.label" 
                  :value="icon.value"
                >
                  <span style="display: flex; align-items: center; gap: 8px;">
                    <el-icon><component :is="getIconComponent(icon.value)" /></el-icon>
                    {{ icon.label }}
                  </span>
                </el-option>
              </el-select>
            </el-form-item>
            
            <el-form-item label="选中图标">
              <el-select v-model="item.activeIcon" placeholder="选择选中图标" style="width: 100%">
                <el-option 
                  v-for="icon in iconOptions" 
                  :key="icon.value" 
                  :label="icon.label" 
                  :value="icon.value"
                />
              </el-select>
            </el-form-item>
            
            <el-form-item label="文字">
              <el-input 
                v-model="item.text" 
                placeholder="请输入文字"
                maxlength="6"
              />
            </el-form-item>
            
            <el-form-item label="链接">
              <el-input 
                v-model="item.link" 
                placeholder="请输入页面路径"
              />
            </el-form-item>
          </div>
        </div>
        
        <div v-if="localConfig.items.length === 0" class="empty-tip">
          暂无菜单项，请点击添加
        </div>
      </div>

      <!-- 预览效果 -->
      <div class="settings-group">
        <div class="group-title">预览效果</div>
        <div 
          class="footer-preview"
          :style="{ backgroundColor: localConfig.backgroundColor }"
        >
          <div 
            v-for="(item, index) in localConfig.items" 
            :key="index"
            class="preview-item"
            :class="{ active: index === 0 }"
            :style="{ 
              color: index === 0 ? localConfig.activeColor : localConfig.inactiveColor 
            }"
          >
            <el-icon class="preview-icon">
              <component :is="getIconComponent(index === 0 ? item.activeIcon : item.icon)" />
            </el-icon>
            <span class="preview-text">{{ item.text }}</span>
          </div>
        </div>
      </div>
    </template>
  </el-form>
</template>

<script setup lang="ts">
import { computed, markRaw } from 'vue'
import { Plus, Delete, House, Grid, ShoppingCart, User, Search, Bell, Star, Setting, ChatDotRound, Goods } from '@element-plus/icons-vue'
import type { FooterConfig, FooterItem } from '../components/types'

const props = defineProps<{
  modelValue: FooterConfig
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: FooterConfig): void
}>()

const localConfig = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})

const predefineColors = [
  '#ffffff',
  '#f5f5f5',
  '#fafafa',
  '#f0f2f5'
]

const activeColors = [
  '#e93323',
  '#ff6b00',
  '#1890ff',
  '#52c41a',
  '#722ed1',
  '#333333'
]

const inactiveColors = [
  '#999999',
  '#666666',
  '#bfbfbf',
  '#8c8c8c'
]

const iconOptions = [
  { label: '首页', value: 'home' },
  { label: '分类', value: 'category' },
  { label: '购物车', value: 'cart' },
  { label: '我的', value: 'user' },
  { label: '搜索', value: 'search' },
  { label: '消息', value: 'bell' },
  { label: '收藏', value: 'star' },
  { label: '设置', value: 'setting' },
  { label: '客服', value: 'chat' },
  { label: '商品', value: 'goods' }
]

const iconComponents: Record<string, any> = {
  'home': markRaw(House),
  'home-fill': markRaw(House),
  'category': markRaw(Grid),
  'category-fill': markRaw(Grid),
  'cart': markRaw(ShoppingCart),
  'cart-fill': markRaw(ShoppingCart),
  'user': markRaw(User),
  'user-fill': markRaw(User),
  'search': markRaw(Search),
  'bell': markRaw(Bell),
  'star': markRaw(Star),
  'setting': markRaw(Setting),
  'chat': markRaw(ChatDotRound),
  'goods': markRaw(Goods)
}

function getIconComponent(iconName: string) {
  return iconComponents[iconName] || House
}

function addMenuItem() {
  if (localConfig.value.items.length >= 5) return
  
  const newItem: FooterItem = {
    icon: 'home',
    activeIcon: 'home-fill',
    text: '新菜单',
    link: '/pages/index/index'
  }
  
  localConfig.value = {
    ...localConfig.value,
    items: [...localConfig.value.items, newItem]
  }
}

function removeMenuItem(index: number) {
  if (localConfig.value.items.length <= 2) return
  
  const newItems = [...localConfig.value.items]
  newItems.splice(index, 1)
  
  localConfig.value = {
    ...localConfig.value,
    items: newItems
  }
}
</script>

<style scoped lang="scss">
.footer-config-editor {
  .settings-group {
    margin-bottom: 20px;
    
    .group-title {
      display: flex;
      justify-content: space-between;
      align-items: center;
      font-size: 13px;
      font-weight: 500;
      color: #666;
      margin-bottom: 12px;
      padding-bottom: 8px;
      border-bottom: 1px dashed #e8e8e8;
    }
  }
  
  .color-picker-row {
    display: flex;
    align-items: center;
  }
  
  .menu-items {
    .menu-item {
      padding: 12px;
      background: #f9f9f9;
      border-radius: 8px;
      margin-bottom: 12px;
      
      &:last-child {
        margin-bottom: 0;
      }
      
      .item-header {
        display: flex;
        justify-content: space-between;
        align-items: center;
        margin-bottom: 8px;
        
        .item-index {
          width: 20px;
          height: 20px;
          line-height: 20px;
          text-align: center;
          background: #e93323;
          color: #fff;
          border-radius: 50%;
          font-size: 12px;
        }
      }
    }
  }
  
  .empty-tip {
    text-align: center;
    color: #999;
    padding: 20px;
    background: #f9f9f9;
    border-radius: 8px;
  }
  
  .footer-preview {
    display: flex;
    justify-content: space-around;
    align-items: center;
    height: 50px;
    border-radius: 8px;
    border: 1px solid #e8e8e8;
    
    .preview-item {
      display: flex;
      flex-direction: column;
      align-items: center;
      gap: 2px;
      
      .preview-icon {
        font-size: 20px;
      }
      
      .preview-text {
        font-size: 10px;
      }
    }
  }
}
</style>
