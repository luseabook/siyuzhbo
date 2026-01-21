#!/usr/bin/env python3
"""
生成小程序 TabBar 图标
"""
from PIL import Image, ImageDraw
import os

# 图标尺寸
SIZE = 81
# 线条宽度
LINE_WIDTH = 3
# 普通颜色
NORMAL_COLOR = (153, 153, 153, 255)  # #999999
# 选中颜色
ACTIVE_COLOR = (255, 77, 79, 255)  # #ff4d4f

OUTPUT_DIR = "frontend/miniprogram/assets/icons"

def draw_home_icon(draw, color, size):
    """绘制首页图标 - 房子形状"""
    margin = 15
    # 屋顶三角形
    roof_top = (size // 2, margin)
    roof_left = (margin, size // 2)
    roof_right = (size - margin, size // 2)
    draw.polygon([roof_top, roof_left, roof_right], outline=color, width=LINE_WIDTH)
    
    # 房子主体
    body_left = margin + 8
    body_right = size - margin - 8
    body_top = size // 2 - 5
    body_bottom = size - margin
    draw.rectangle([body_left, body_top, body_right, body_bottom], outline=color, width=LINE_WIDTH)
    
    # 门
    door_width = 14
    door_left = size // 2 - door_width // 2
    door_right = size // 2 + door_width // 2
    door_top = size - margin - 20
    door_bottom = size - margin
    draw.rectangle([door_left, door_top, door_right, door_bottom], outline=color, width=LINE_WIDTH)

def draw_category_icon(draw, color, size):
    """绘制分类图标 - 网格形状"""
    margin = 18
    gap = 8
    cell_size = (size - 2 * margin - gap) // 2
    
    # 左上
    draw.rectangle([margin, margin, margin + cell_size, margin + cell_size], outline=color, width=LINE_WIDTH)
    # 右上
    draw.rectangle([margin + cell_size + gap, margin, size - margin, margin + cell_size], outline=color, width=LINE_WIDTH)
    # 左下
    draw.rectangle([margin, margin + cell_size + gap, margin + cell_size, size - margin], outline=color, width=LINE_WIDTH)
    # 右下
    draw.rectangle([margin + cell_size + gap, margin + cell_size + gap, size - margin, size - margin], outline=color, width=LINE_WIDTH)

def draw_cart_icon(draw, color, size):
    """绘制购物车图标"""
    margin = 15
    
    # 购物车主体
    cart_left = margin + 5
    cart_right = size - margin
    cart_top = margin + 15
    cart_bottom = size - margin - 15
    
    # 梯形购物车
    draw.polygon([
        (cart_left + 5, cart_top),
        (cart_right - 5, cart_top),
        (cart_right, cart_bottom),
        (cart_left, cart_bottom)
    ], outline=color, width=LINE_WIDTH)
    
    # 把手
    handle_y = margin + 5
    draw.line([(margin, handle_y), (cart_left + 10, handle_y), (cart_left + 5, cart_top)], fill=color, width=LINE_WIDTH)
    
    # 轮子
    wheel_y = size - margin - 5
    wheel_radius = 5
    draw.ellipse([cart_left + 8 - wheel_radius, wheel_y - wheel_radius, 
                  cart_left + 8 + wheel_radius, wheel_y + wheel_radius], outline=color, width=LINE_WIDTH)
    draw.ellipse([cart_right - 12 - wheel_radius, wheel_y - wheel_radius,
                  cart_right - 12 + wheel_radius, wheel_y + wheel_radius], outline=color, width=LINE_WIDTH)

def draw_user_icon(draw, color, size):
    """绘制用户图标 - 人形"""
    center_x = size // 2
    margin = 15
    
    # 头部圆形
    head_radius = 12
    head_y = margin + head_radius + 5
    draw.ellipse([center_x - head_radius, head_y - head_radius,
                  center_x + head_radius, head_y + head_radius], outline=color, width=LINE_WIDTH)
    
    # 身体 - 半圆弧
    body_top = head_y + head_radius + 8
    body_width = 28
    draw.arc([center_x - body_width, body_top - 10,
              center_x + body_width, size - margin + 20], 
             start=0, end=180, fill=color, width=LINE_WIDTH)

def create_icon(name, draw_func):
    """创建图标"""
    # 普通状态
    img = Image.new('RGBA', (SIZE, SIZE), (255, 255, 255, 0))
    draw = ImageDraw.Draw(img)
    draw_func(draw, NORMAL_COLOR, SIZE)
    img.save(os.path.join(OUTPUT_DIR, f"{name}.png"))
    print(f"Created {name}.png")
    
    # 选中状态
    img_active = Image.new('RGBA', (SIZE, SIZE), (255, 255, 255, 0))
    draw_active = ImageDraw.Draw(img_active)
    draw_func(draw_active, ACTIVE_COLOR, SIZE)
    img_active.save(os.path.join(OUTPUT_DIR, f"{name}-active.png"))
    print(f"Created {name}-active.png")

def main():
    os.makedirs(OUTPUT_DIR, exist_ok=True)
    
    create_icon("home", draw_home_icon)
    create_icon("category", draw_category_icon)
    create_icon("cart", draw_cart_icon)
    create_icon("user", draw_user_icon)
    
    print("\nAll icons generated successfully!")

if __name__ == "__main__":
    main()
