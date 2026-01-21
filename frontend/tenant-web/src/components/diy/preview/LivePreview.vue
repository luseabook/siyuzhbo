<template>
  <div class="live-preview" :style="containerStyle">
    <!-- 标题 -->
    <div v-if="props.showTitle" class="live-title">
      <span class="title-text">{{ props.title }}</span>
      <span class="title-more">更多 ></span>
    </div>
    
    <!-- 卡片布局 -->
    <template v-if="props.layout === 'card'">
      <div v-if="liveRooms.length > 0" class="live-card-list">
        <div 
          v-for="room in liveRooms" 
          :key="room.id" 
          class="live-card"
          :style="{ '--theme-color': props.themeColor }"
        >
          <div class="card-cover">
            <img :src="room.cover" :alt="room.title" />
            <div v-if="props.showStatus" :class="['status-tag', room.status]">
              {{ getStatusText(room.status) }}
            </div>
            <div v-if="props.showViewers && room.status === 'live'" class="viewers-count">
              <el-icon><View /></el-icon>
              {{ formatViewers(room.viewers) }}
            </div>
          </div>
          <div class="card-info">
            <div class="room-title">{{ room.title }}</div>
            <div class="anchor-info">
              <img :src="room.anchorAvatar" class="anchor-avatar" />
              <span class="anchor-name">{{ room.anchorName }}</span>
            </div>
          </div>
        </div>
      </div>
      <div v-else class="empty-live">
        <el-icon :size="32"><VideoCamera /></el-icon>
        <span>暂无直播</span>
      </div>
    </template>
    
    <!-- 列表布局 -->
    <template v-else-if="props.layout === 'list'">
      <div v-if="liveRooms.length > 0" class="live-list">
        <div 
          v-for="room in liveRooms" 
          :key="room.id" 
          class="live-list-item"
          :style="{ '--theme-color': props.themeColor }"
        >
          <div class="list-cover">
            <img :src="room.cover" :alt="room.title" />
            <div v-if="props.showStatus" :class="['status-tag', room.status]">
              {{ getStatusText(room.status) }}
            </div>
          </div>
          <div class="list-info">
            <div class="room-title">{{ room.title }}</div>
            <div class="anchor-info">
              <img :src="room.anchorAvatar" class="anchor-avatar" />
              <span class="anchor-name">{{ room.anchorName }}</span>
            </div>
            <div v-if="props.showViewers && room.status === 'live'" class="viewers-count">
              <el-icon><View /></el-icon>
              {{ formatViewers(room.viewers) }} 人观看
            </div>
          </div>
          <button class="enter-btn" :style="{ backgroundColor: props.themeColor }">
            {{ room.status === 'live' ? '进入直播' : room.status === 'upcoming' ? '预约' : '观看回放' }}
          </button>
        </div>
      </div>
      <div v-else class="empty-live">
        <el-icon :size="32"><VideoCamera /></el-icon>
        <span>暂无直播</span>
      </div>
    </template>
    
    <!-- 悬浮按钮布局 -->
    <template v-else-if="props.layout === 'float'">
      <div 
        :class="['live-float-btn', props.floatPosition]"
        :style="{ '--theme-color': props.themeColor }"
      >
        <div class="float-icon">
          <el-icon :size="24"><VideoCamera /></el-icon>
        </div>
        <div class="float-text">
          <span v-if="hasLiveRoom" class="live-indicator"></span>
          {{ hasLiveRoom ? '直播中' : '直播间' }}
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { VideoCamera, View } from '@element-plus/icons-vue'
import type { LiveEntryProps } from '../components/types'

const props = defineProps<{ props: LiveEntryProps }>()

// 容器样式
const containerStyle = computed(() => ({
  marginTop: `${props.props.marginTop || 0}px`,
  marginBottom: `${props.props.marginBottom || 0}px`,
  marginLeft: `${props.props.marginLeft || 0}px`,
  marginRight: `${props.props.marginRight || 0}px`,
  backgroundColor: props.props.backgroundColor || 'transparent',
  backgroundImage: props.props.backgroundImage ? `url(${props.props.backgroundImage})` : 'none',
  position: props.props.layout === 'float' ? 'relative' : 'static',
  minHeight: props.props.layout === 'float' ? '100px' : 'auto'
}))

// 模拟直播间数据
const liveRooms = computed(() => {
  const limit = props.props.limit || 4
  const source = props.props.source || 'live'
  
  // 根据数据源筛选模拟数据
  const mockRooms = [
    { id: 1, title: '新品首发直播', cover: 'https://via.placeholder.com/300x200/e93323/fff?text=LIVE', anchorName: '主播小美', anchorAvatar: 'https://via.placeholder.com/40/e93323/fff?text=A', status: 'live', viewers: 1234 },
    { id: 2, title: '限时特惠专场', cover: 'https://via.placeholder.com/300x200/ff6b00/fff?text=LIVE', anchorName: '主播小帅', anchorAvatar: 'https://via.placeholder.com/40/ff6b00/fff?text=B', status: 'live', viewers: 5678 },
    { id: 3, title: '明日预告直播', cover: 'https://via.placeholder.com/300x200/999/fff?text=预告', anchorName: '主播小红', anchorAvatar: 'https://via.placeholder.com/40/999/fff?text=C', status: 'upcoming', viewers: 0 },
    { id: 4, title: '精彩回放', cover: 'https://via.placeholder.com/300x200/666/fff?text=回放', anchorName: '主播小明', anchorAvatar: 'https://via.placeholder.com/40/666/fff?text=D', status: 'replay', viewers: 9999 }
  ]
  
  let filtered = mockRooms
  if (source === 'live') {
    filtered = mockRooms.filter(r => r.status === 'live')
  } else if (source === 'upcoming') {
    filtered = mockRooms.filter(r => r.status === 'upcoming')
  } else if (source === 'replay') {
    filtered = mockRooms.filter(r => r.status === 'replay')
  }
  
  return filtered.slice(0, limit)
})

const hasLiveRoom = computed(() => liveRooms.value.some(r => r.status === 'live'))

function getStatusText(status: string) {
  const map: Record<string, string> = {
    live: '直播中',
    upcoming: '预告',
    replay: '回放'
  }
  return map[status] || status
}

function formatViewers(count: number) {
  if (count >= 10000) {
    return (count / 10000).toFixed(1) + 'w'
  }
  return count.toString()
}
</script>

<style scoped lang="scss">
.live-preview {
  padding: 12px;
  background: #fff;
}

.live-title {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
  
  .title-text {
    font-size: 16px;
    font-weight: 600;
    color: #333;
  }
  
  .title-more {
    font-size: 12px;
    color: #999;
  }
}

// 卡片布局
.live-card-list {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 10px;
}

.live-card {
  border-radius: 8px;
  overflow: hidden;
  background: #fff;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
  
  .card-cover {
    position: relative;
    aspect-ratio: 3/2;
    
    img {
      width: 100%;
      height: 100%;
      object-fit: cover;
    }
    
    .status-tag {
      position: absolute;
      top: 8px;
      left: 8px;
      padding: 2px 8px;
      border-radius: 4px;
      font-size: 11px;
      color: #fff;
      
      &.live {
        background: var(--theme-color, #e93323);
        animation: pulse 1.5s infinite;
      }
      
      &.upcoming {
        background: #ff9800;
      }
      
      &.replay {
        background: #666;
      }
    }
    
    .viewers-count {
      position: absolute;
      bottom: 8px;
      right: 8px;
      display: flex;
      align-items: center;
      gap: 4px;
      padding: 2px 8px;
      background: rgba(0, 0, 0, 0.6);
      border-radius: 4px;
      font-size: 11px;
      color: #fff;
    }
  }
  
  .card-info {
    padding: 10px;
    
    .room-title {
      font-size: 14px;
      font-weight: 500;
      color: #333;
      margin-bottom: 8px;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    
    .anchor-info {
      display: flex;
      align-items: center;
      gap: 6px;
      
      .anchor-avatar {
        width: 20px;
        height: 20px;
        border-radius: 50%;
      }
      
      .anchor-name {
        font-size: 12px;
        color: #666;
      }
    }
  }
}

// 列表布局
.live-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.live-list-item {
  display: flex;
  align-items: center;
  padding: 10px;
  background: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
  
  .list-cover {
    position: relative;
    width: 100px;
    height: 70px;
    border-radius: 6px;
    overflow: hidden;
    flex-shrink: 0;
    
    img {
      width: 100%;
      height: 100%;
      object-fit: cover;
    }
    
    .status-tag {
      position: absolute;
      top: 4px;
      left: 4px;
      padding: 1px 6px;
      border-radius: 3px;
      font-size: 10px;
      color: #fff;
      
      &.live {
        background: var(--theme-color, #e93323);
      }
      
      &.upcoming {
        background: #ff9800;
      }
      
      &.replay {
        background: #666;
      }
    }
  }
  
  .list-info {
    flex: 1;
    padding: 0 12px;
    min-width: 0;
    
    .room-title {
      font-size: 14px;
      font-weight: 500;
      color: #333;
      margin-bottom: 6px;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    
    .anchor-info {
      display: flex;
      align-items: center;
      gap: 6px;
      margin-bottom: 4px;
      
      .anchor-avatar {
        width: 18px;
        height: 18px;
        border-radius: 50%;
      }
      
      .anchor-name {
        font-size: 12px;
        color: #666;
      }
    }
    
    .viewers-count {
      display: flex;
      align-items: center;
      gap: 4px;
      font-size: 11px;
      color: #999;
    }
  }
  
  .enter-btn {
    flex-shrink: 0;
    padding: 6px 12px;
    border: none;
    border-radius: 14px;
    font-size: 12px;
    color: #fff;
    cursor: pointer;
    
    &:hover {
      opacity: 0.9;
    }
  }
}

// 悬浮按钮布局
.live-float-btn {
  position: absolute;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  width: 60px;
  height: 60px;
  background: var(--theme-color, #e93323);
  border-radius: 50%;
  color: #fff;
  cursor: pointer;
  box-shadow: 0 4px 12px rgba(233, 51, 35, 0.4);
  
  &.left-bottom {
    left: 16px;
    bottom: 16px;
  }
  
  &.right-bottom {
    right: 16px;
    bottom: 16px;
  }
  
  &.left-top {
    left: 16px;
    top: 16px;
  }
  
  &.right-top {
    right: 16px;
    top: 16px;
  }
  
  .float-icon {
    margin-bottom: 2px;
  }
  
  .float-text {
    display: flex;
    align-items: center;
    gap: 4px;
    font-size: 10px;
    
    .live-indicator {
      width: 6px;
      height: 6px;
      background: #fff;
      border-radius: 50%;
      animation: pulse 1.5s infinite;
    }
  }
}

.empty-live {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 40px 0;
  color: #999;
  gap: 8px;
}

@keyframes pulse {
  0%, 100% {
    opacity: 1;
  }
  50% {
    opacity: 0.5;
  }
}
</style>
