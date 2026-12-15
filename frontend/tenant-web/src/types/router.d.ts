/**
 * 路由 meta 的类型声明。
 *
 * 这些字段是菜单/页头渲染的唯一文案来源：
 *  - title      页面标题，同时用于页头与菜单文案（未设置 menuLabel 时）
 *  - menuLabel  菜单短文案（菜单里需要比页头更短时使用）
 *  - menuIcon   菜单项图标（默认不显示，仅少数条目需要）
 *  - hidden     不进菜单的页面（详情页、独立页、重定向、暂时下线的功能）
 *  - activeMenu 详情页需要高亮的菜单路径
 */
import 'vue-router'

declare module 'vue-router' {
  interface RouteMeta {
    title?: string
    menuLabel?: string
    menuIcon?: string
    hidden?: boolean
    activeMenu?: string
    standalone?: boolean
    icon?: string
  }
}
