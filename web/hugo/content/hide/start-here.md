---
title: 从这里开始写博客
date: 2026-11-29T09:00:00+08:00
draft: false
categories: [建站]
tags: [Hugo, 写作]
cover: images/banner-600w.webp
comment_id: start-here
---

这篇示例展示一篇 Markdown 文章怎样生成独立页面，并出现在对应的分类和标签下。

<!--more-->

## 新建文章

在 `web/hugo` 中运行 `hugo new content post/my-note.md`。生成的文件带有标题、日期、分类、标签和草稿状态。

### 写入标题和正文

在元数据之后用 Markdown 写正文。二至四级标题会自动出现在目录里，点击目录即可跳到对应小节。

## 添加配图

把可重用的图片放到 `static/images/`。例如，`static/images/diagram.webp` 可以写成 `![图示](/images/diagram.webp)`。

## 预览和发布

用 `hugo server -D --renderToMemory` 预览草稿。写完后将 `draft` 改为 `false`，再运行 `hugo --minify --cleanDestinationDir`，由 Nginx 托管生成的 `public/` 目录。
