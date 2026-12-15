<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()

interface MarketingTool {
  id: string
  name: string
  description: string
  icon: string
  route: string
  category: string
  status: 'active' | 'coming'
}

const tools = ref<MarketingTool[]>([
  // 已上线
  { id: 'coupon', name: '优惠券', description: '创建优惠券吸引用户下单', icon: '🎫', route: '/marketing/coupon', category: '促销工具', status: 'active' },
  { id: 'seckill', name: '秒杀活动', description: '限时特惠促进转化', icon: '⚡', route: '/marketing/seckill', category: '促销工具', status: 'active' },
  { id: 'combination', name: '拼团活动', description: '多人拼团享优惠', icon: '👥', route: '/marketing/combination', category: '促销工具', status: 'active' },
  { id: 'promotion', name: '促销活动', description: '活动列表/报名统计', icon: '🏷️', route: '/marketing/promotion', category: '促销工具', status: 'active' },
  { id: 'full-reduction', name: '满减满折', description: '满减/满折/N元N件通用促销', icon: '💰', route: '/marketing/full-reduction', category: '促销工具', status: 'active' },
  // 第二批次上线
  { id: 'sign-in', name: '签到有礼', description: '每日签到领积分，提升留存', icon: '📅', route: '/marketing/sign-in', category: '留存复购', status: 'active' },
  { id: 'points-mall', name: '积分商城', description: '积分兑换商品，消耗积分', icon: '🎁', route: '/marketing/points-mall', category: '留存复购', status: 'active' },
  { id: 'task-center', name: '任务中心', description: '完成任务赚积分，提升活跃', icon: '✅', route: '/marketing/task-center', category: '留存复购', status: 'active' },
  // 第四批次上线
  { id: 'bargain', name: '砍价活动', description: '邀请好友砍价，社交裂变', icon: '🔪', route: '/marketing/bargain', category: '裂变增长', status: 'active' },
  { id: 'lottery', name: '转盘抽奖', description: '大转盘/刮刮乐/九宫格', icon: '🎰', route: '/marketing/lottery', category: '互动游戏', status: 'active' },
  { id: 'presale', name: '预售活动', description: '新品预售锁定客户', icon: '📦', route: '/marketing/presale', category: '促销工具', status: 'active' }
])

const categories = ['促销工具', '留存复购', '裂变增长', '互动游戏']

const getToolsByCategory = (cat: string) => tools.value.filter(t => t.category === cat)

const goTo = (tool: MarketingTool) => {
  if (tool.status === 'coming') return
  router.push(tool.route)
}
</script>

<template>
  <div class="marketing-center">
    <div v-for="cat in categories" :key="cat" class="category-section">
      <h3 class="category-title">{{ cat }}</h3>
      <div class="tools-grid">
        <div
          v-for="tool in getToolsByCategory(cat)"
          :key="tool.id"
          class="tool-card"
          :class="{ 'is-coming': tool.status === 'coming' }"
          @click="goTo(tool)"
        >
          <div class="tool-icon">{{ tool.icon }}</div>
          <div class="tool-info">
            <div class="tool-name">
              {{ tool.name }}
              <el-tag v-if="tool.status === 'coming'" size="small" type="info" style="margin-left: 6px">即将上线</el-tag>
            </div>
            <div class="tool-desc">{{ tool.description }}</div>
          </div>
          <el-icon v-if="tool.status === 'active'" class="tool-arrow"><ArrowRight /></el-icon>
        </div>
      </div>
    </div>
  </div>
</template>

<script lang="ts">
import { ArrowRight } from '@element-plus/icons-vue'
export default { components: { ArrowRight } }
</script>

<style scoped>
.marketing-center {
  padding: 20px;
}
.category-section {
  margin-bottom: 32px;
}
.category-title {
  font-size: 16px;
  font-weight: 600;
  color: #303133;
  margin-bottom: 16px;
  padding-left: 12px;
  border-left: 3px solid #409eff;
}
.tools-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 16px;
}
.tool-card {
  display: flex;
  align-items: center;
  padding: 20px;
  background: #fff;
  border-radius: 8px;
  border: 1px solid #ebeef5;
  cursor: pointer;
  transition: all 0.25s ease;
}
.tool-card:hover:not(.is-coming) {
  border-color: #409eff;
  box-shadow: 0 4px 12px rgba(64, 158, 255, 0.15);
  transform: translateY(-2px);
}
.tool-card.is-coming {
  opacity: 0.55;
  cursor: default;
}
.tool-icon {
  font-size: 36px;
  margin-right: 16px;
  flex-shrink: 0;
}
.tool-info {
  flex: 1;
  min-width: 0;
}
.tool-name {
  font-size: 15px;
  font-weight: 600;
  color: #303133;
  margin-bottom: 4px;
  display: flex;
  align-items: center;
}
.tool-desc {
  font-size: 13px;
  color: #909399;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.tool-arrow {
  color: #c0c4cc;
  font-size: 16px;
  flex-shrink: 0;
  margin-left: 12px;
}
</style>
