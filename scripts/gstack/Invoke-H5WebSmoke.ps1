param(
    [string]$BaseUrl = 'http://localhost:5174',
    [string]$UserToken = $env:GSTACK_H5_TOKEN,
    [string]$GoodsId = $env:GSTACK_H5_GOODS_ID,
    [string]$ArtifactsRoot = '',
    [switch]$DryRun
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

. (Join-Path $PSScriptRoot 'Common.ps1')

$null = New-GstackRunContext -Target 'h5-web' -ArtifactsRoot $ArtifactsRoot -DryRun:$DryRun

$pages = @(
    @{ Name = 'home';     Url = (Get-H5PageUrl -BaseUrl $BaseUrl -PagePath '/pages/index/index');    Expected = @() },
    @{ Name = 'category'; Url = (Get-H5PageUrl -BaseUrl $BaseUrl -PagePath '/pages/category/index'); Expected = @('商品分类') },
    @{ Name = 'cart';     Url = (Get-H5PageUrl -BaseUrl $BaseUrl -PagePath '/pages/cart/index');     Expected = @('购物车') },
    @{ Name = 'login';    Url = (Get-H5PageUrl -BaseUrl $BaseUrl -PagePath '/pages/login/index');    Expected = @('登录') }
)

if ($GoodsId) {
    $detailUrl = Get-H5PageUrl -BaseUrl $BaseUrl -PagePath "/pages/goods/detail?id=$GoodsId"
    $pages += @{ Name = 'goods-detail'; Url = $detailUrl; Expected = @('商品详情') }
}

if ($UserToken) {
    try {
        Invoke-H5TokenLogin -BaseUrl $BaseUrl -Token $UserToken
    } catch {
        Add-TargetFailure -Name 'token-bootstrap' -Url (Get-H5PageUrl -BaseUrl $BaseUrl -PagePath '/pages/index/index') -Error $_.Exception.Message | Out-Null
    }

    $pages += @(
        @{ Name = 'user-center'; Url = (Get-H5PageUrl -BaseUrl $BaseUrl -PagePath '/pages/user/index');        Expected = @() },
        @{ Name = 'order-list';  Url = (Get-H5PageUrl -BaseUrl $BaseUrl -PagePath '/pages/order/list');        Expected = @('我的订单') },
        @{ Name = 'coupon-list'; Url = (Get-H5PageUrl -BaseUrl $BaseUrl -PagePath '/pages/users/coupon/list'); Expected = @('我的优惠券') }
    )
}

foreach ($page in $pages) {
    Invoke-PageAudit -Name $page.Name -Url $page.Url -ExpectedTexts $page.Expected | Out-Null
}

$result = Complete-TargetRun
Write-Host "H5 Web smoke 已完成。状态: $($result.Status)。输出目录: $($result.RunDir)" -ForegroundColor Green
return $result
