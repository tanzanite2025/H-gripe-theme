<template>
  <Card class="customer-service-conversation-detail h-full min-h-0 min-w-0 gap-0 overflow-hidden py-0">
    <template v-if="selectedConversation">
      <div class="min-h-0 max-h-[55cqh] overflow-y-auto">
        <CardHeader class="shrink-0 border-b bg-muted/30 px-3 pt-2 [.border-b]:pb-2 lg:px-4 lg:pt-3 lg:[.border-b]:pb-4">
          <div class="flex flex-col gap-2 lg:flex-row lg:items-start lg:justify-between lg:gap-3">
            <div class="min-w-0">
              <div class="flex min-w-0 items-center gap-2">
                <CardTitle class="truncate">{{ selectedConversation.customer_name || '匿名客户' }}</CardTitle>
                <Button
                  type="button"
                  variant="outline"
                  size="icon-sm"
                  class="shrink-0"
                  aria-label="查看客户上下文"
                  @click="emit('open-context')"
                >
                  <Info class="size-3.5" />
                </Button>
              </div>
              <CardDescription class="hidden break-all lg:block">
                {{ selectedConversation.conversation_id || selectedConversation.ticket_number || selectedConversation.id }}
              </CardDescription>
            </div>

            <div
              class="grid min-w-0 items-center gap-x-2 gap-y-1 lg:flex lg:flex-wrap lg:justify-end lg:gap-y-2"
              :class="{ 'grid-cols-[minmax(0,1fr)_minmax(0,1.25fr)_auto]': canEdit }"
            >
              <div class="flex min-w-0 flex-col lg:flex-row lg:items-center lg:gap-2">
                <span class="shrink-0 text-xs text-muted-foreground lg:text-[14px]">接待客服</span>
                <strong class="truncate text-[14px] font-black text-foreground">
                  {{ assigneeName(selectedConversation.assigned_to, assignableAgents, authStore.user) }}
                </strong>
              </div>
              <template v-if="canEdit">
                <Select v-model="transferModel" :disabled="!hasAssignableAgents">
                  <SelectTrigger size="sm" class="min-w-0 lg:w-40 [&>svg]:shrink-0" aria-label="选择转接客服">
                    <SelectValue class="min-w-0 truncate" :placeholder="hasAssignableAgents ? '选择客服' : '暂无可转接客服'" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem v-for="agent in assignableAgents" :key="agent.user_id || agent.id" :value="String(agent.user_id || agent.id)">
                      {{ agentDisplayName(agent) }}
                    </SelectItem>
                  </SelectContent>
                </Select>
                <Button
                  variant="outline"
                  size="sm"
                  class="rounded-full"
                  :disabled="transferring || !transferModel || !hasAssignableAgents"
                  @click="emit('transfer')"
                >
                  <ArrowRightLeft v-if="!transferring" class="size-3.5" />
                  <LoaderCircle v-else class="size-3.5 animate-spin" />
                  转接
                </Button>
              </template>
            </div>
          </div>
        </CardHeader>

        <div v-if="messagesError || messageReadReceiptError" role="alert" class="border-b border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-950">
          <p class="font-semibold">{{ messagesError ? '暂时无法确认最新消息' : '消息已读状态尚未确认' }}</p>
          <p class="mt-1">{{ messagesError || messageReadReceiptError }}</p>
          <Button variant="outline" size="sm" class="mt-2" :disabled="messagesLoading" @click="emit('refresh-messages')">重新读取消息</Button>
        </div>
      </div>

      <CardContent class="flex min-h-0 min-w-0 flex-1 flex-col p-0">
        <div
          ref="messageContainerRef"
          class="relative min-h-0 flex-1 overflow-y-auto px-4 py-4"
          @scroll="handleMessageScroll"
        >
          <div v-if="messagesLoading" class="absolute inset-0 z-10 flex items-center justify-center bg-card/75">
            <LoaderCircle class="size-5 animate-spin text-primary" />
          </div>
          <div v-else-if="messages.length === 0 && !messagesError" class="flex h-72 flex-col items-center justify-center text-muted-foreground">
            <MessageCircleOff class="mb-2 size-7 opacity-55" />
            <span class="text-[14px]">暂无消息记录</span>
          </div>
          <div v-else class="space-y-3">
            <article
              v-for="message in messages"
              :key="message.id"
              class="max-w-[86%] rounded-2xl border px-4 py-3 text-sm"
 :class="message.is_agent ? 'ml-auto border-blue-200 bg-blue-50/75': 'mr-auto border-border bg-muted/45'"
            >
              <header class="flex flex-wrap items-center justify-between gap-x-4 gap-y-1">
                <div class="flex items-center gap-2">
 <span class="text-[14px] font-black">{{ message.sender_name || (message.is_agent ? '客服': '客户') }}</span>
                  <AdminStatusBadge :tone="message.is_agent ? 'blue' : 'gray'">
                    {{ message.is_agent ? '客服' : '客户' }}
                  </AdminStatusBadge>
                </div>
                <time class="text-[14px] text-muted-foreground">{{ formatDate(message.created_at) }}</time>
              </header>

              <div
                v-if="isConfigConfirmMessage(message)"
                class="mt-3 rounded-2xl border border-blue-200 bg-blue-50/70 p-3"
              >
                <div class="mb-2 text-[14px] font-black uppercase tracking-widest text-blue-600">
                  配置确认请求
                </div>
                <div class="flex gap-3">
                  <div class="size-16 shrink-0 overflow-hidden rounded-xl bg-muted">
                    <img
                      v-if="configProduct(message).thumbnail"
                      :src="configProduct(message).thumbnail"
                      :alt="configProduct(message).title || 'Product'"
                      class="size-full object-cover"
                    />
                  </div>
                  <div class="min-w-0 flex-1">
                    <a
                      v-if="configProduct(message).url"
                      :href="configProduct(message).url"
                      target="_blank"
                      rel="noreferrer"
                      class="block truncate text-sm font-black text-foreground underline-offset-4 hover:underline"
                    >
                      {{ configProduct(message).title || message.content || message.message }}
                    </a>
                    <p v-else class="truncate text-sm font-black text-foreground">
                      {{ configProduct(message).title || message.content || message.message }}
                    </p>
                    <p v-if="configProduct(message).price" class="mt-1 text-[14px] font-bold text-emerald-600">
                      {{ configProduct(message).price }}
                    </p>
                    <p v-if="configProduct(message).sku" class="mt-1 text-[14px] text-muted-foreground">
                      SKU：{{ configProduct(message).sku }}
                    </p>
                  </div>
                </div>
                <div class="mt-3 rounded-xl bg-white/70 px-3 py-2 text-[14px] leading-5 text-muted-foreground">
                  <p v-if="configSelection(message).variant_title" class="font-bold text-foreground">
                    已选：{{ configSelection(message).variant_title }}
                  </p>
                  <div v-if="configOptionRows(message).length" class="mt-2 grid grid-cols-1 gap-2 sm:grid-cols-2">
                    <div
                      v-for="option in configOptionRows(message)"
                      :key="option.key"
                      class="rounded-xl border border-blue-100 bg-blue-50/50 px-2.5 py-2"
                    >
                      <span class="block text-[14px] font-black uppercase tracking-wider text-blue-500">
                        {{ option.label }}
                      </span>
                      <span class="mt-0.5 block font-bold text-foreground">
                        {{ option.value }}<span v-if="option.unit"> {{ option.unit }}</span>
                      </span>
                    </div>
                  </div>
                  <p v-if="configSelection(message).weight_grams" class="mt-2">
                    重量：{{ configSelection(message).weight_grams }}g
                  </p>
                  <p
                    v-if="!configOptionRows(message).length && !configSelection(message).variant_title && !configSelection(message).weight_grams"
                  >
                    客户请求客服确认该产品配置。
                  </p>
                </div>
              </div>

              <div
                v-else-if="isOrderMessage(message)"
                class="mt-3 rounded-2xl border border-emerald-200 bg-emerald-50/70 p-3"
              >
                <div class="mb-2 text-[14px] font-black uppercase tracking-widest text-emerald-600">
                  订单确认请求
                </div>
                <div class="flex items-start justify-between gap-3">
                  <div class="min-w-0 flex-1">
                    <a
                      v-if="orderPayload(message).url"
                      :href="orderPayload(message).url"
                      target="_blank"
                      rel="noreferrer"
                      class="block truncate text-sm font-black text-foreground underline-offset-4 hover:underline"
                    >
                      {{ orderPayload(message).title || message.content || message.message }}
                    </a>
                    <p v-else class="truncate text-sm font-black text-foreground">
                      {{ orderPayload(message).title || message.content || message.message }}
                    </p>
                    <p class="mt-1 text-[14px] font-bold text-emerald-700">
                      {{ formatOrderTotal(orderPayload(message)) }}
                    </p>
                  </div>
                  <AdminStatusBadge tone="green">
                    {{ orderPayload(message).status || 'order' }}
                  </AdminStatusBadge>
                </div>
                <div class="mt-2 flex flex-wrap gap-2 text-[14px] text-muted-foreground">
                  <span v-if="orderPayload(message).payment_status">支付：{{ orderPayload(message).payment_status }}</span>
                  <span v-if="orderPayload(message).shipping_status">物流：{{ orderPayload(message).shipping_status }}</span>
                  <span v-if="orderPayload(message).item_count">商品：{{ orderPayload(message).item_count }} 件</span>
                </div>
                <div v-if="orderItems(message).length" class="mt-3 space-y-2">
                  <article
                    v-for="item in orderItems(message).slice(0, 4)"
                    :key="item.id || `${item.product_id}-${item.sku}`"
                    class="rounded-xl border border-emerald-100 bg-white/70 px-3 py-2 text-[14px]"
                  >
                    <div class="flex items-center justify-between gap-2">
 <p class="truncate font-bold text-foreground">{{ item.title || item.product_name || 'Product'}}</p>
                      <span class="shrink-0 font-mono text-muted-foreground">x{{ item.quantity || 1 }}</span>
                    </div>
                    <p v-if="item.sku" class="mt-1 text-[14px] text-muted-foreground">SKU：{{ item.sku }}</p>
                  </article>
                  <p v-if="orderItems(message).length > 4" class="text-[14px] text-muted-foreground">
                    还有 {{ orderItems(message).length - 4 }} 个商品
                  </p>
                </div>
              </div>

              <div
                v-else-if="isProductMessage(message)"
                class="mt-3 rounded-2xl border border-violet-200 bg-violet-50/70 p-3"
              >
                <div class="mb-2 text-[14px] font-black uppercase tracking-widest text-violet-600">
                  产品链接
                </div>
                <div class="flex gap-3">
                  <div class="size-16 shrink-0 overflow-hidden rounded-xl bg-muted">
                    <img
                      v-if="productPayload(message).thumbnail"
                      :src="productPayload(message).thumbnail"
                      :alt="productPayload(message).title || 'Product'"
                      class="size-full object-cover"
                    />
                    <div v-else class="flex size-full items-center justify-center text-muted-foreground">
                      <Package class="size-5 opacity-50" />
                    </div>
                  </div>
                  <div class="min-w-0 flex-1">
                    <a
                      v-if="productPayload(message).url"
                      :href="productPayload(message).url"
                      target="_blank"
                      rel="noreferrer"
                      class="block truncate text-sm font-black text-foreground underline-offset-4 hover:underline"
                    >
                      {{ productPayload(message).title || message.content || message.message }}
                    </a>
                    <p v-else class="truncate text-sm font-black text-foreground">
                      {{ productPayload(message).title || message.content || message.message }}
                    </p>
                    <p v-if="formatProductPrice(productPayload(message))" class="mt-1 text-[14px] font-bold text-emerald-600">
                      {{ formatProductPrice(productPayload(message)) }}
                    </p>
                    <p v-if="productPayload(message).sku" class="mt-1 text-[14px] text-muted-foreground">
                      SKU：{{ productPayload(message).sku }}
                    </p>
                    <p v-if="productPayload(message).url" class="mt-1 truncate text-[14px] text-muted-foreground">
                      {{ productPayload(message).url }}
                    </p>
                  </div>
                </div>
              </div>

              <div
                v-else-if="isVideoMessage(message)"
                class="mt-3 rounded-2xl border border-slate-200 bg-slate-50/70 p-3"
              >
                <div class="mb-2 text-[14px] font-black uppercase tracking-widest text-slate-600">
                  视频
                </div>
                <div class="space-y-3">
                  <video
                    v-if="videoPayload(message).url"
                    class="max-h-72 w-full rounded-xl bg-black"
                    controls
                    playsinline
                    preload="metadata"
                    :poster="videoPayload(message).thumbnail || ''"
                    @loadedmetadata="handleMessageMediaLoad"
                  >
                    <source :src="videoPayload(message).url" />
                  </video>
                  <div class="min-w-0">
                    <p class="truncate text-sm font-black text-foreground">
                      {{ videoPayload(message).title || message.content || message.message }}
                    </p>
                    <p v-if="videoPayload(message).url" class="mt-1 truncate text-[14px] text-muted-foreground">
                      {{ videoPayload(message).url }}
                    </p>
                  </div>
                </div>
              </div>

              <p v-else class="mt-2 whitespace-pre-wrap break-words leading-6">{{ message.content || message.message }}</p>
              <div v-if="message.message_type === 'image' && messageAttachments(message).length" class="mt-2 grid gap-2">
                <button
                  v-for="(attachmentUrl, attachmentIndex) in messageAttachments(message)"
                  :key="attachmentUrl"
                  type="button"
                  class="group block w-fit max-w-full cursor-zoom-in overflow-hidden rounded-xl focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2"
                  :aria-label="`查看第 ${attachmentIndex + 1} 张客服图片`"
                  @click="openImageLightbox(messageAttachments(message), attachmentIndex)"
                >
                  <img
                    :src="attachmentUrl"
                    alt="客服图片附件"
                    class="max-h-64 max-w-full rounded-xl object-contain transition-opacity group-hover:opacity-85"
                    @load="handleMessageMediaLoad"
                  />
                </button>
              </div>
              <a
                v-if="message.message_type === 'link' && message.metadata?.url"
                :href="message.metadata.url"
                target="_blank"
                rel="noreferrer"
                class="mt-2 block rounded-xl border border-emerald-200 bg-emerald-50/60 px-3 py-2 text-[14px] text-emerald-700 underline-offset-4 hover:underline"
              >
                <span class="block font-black">{{ message.metadata.title || message.content || message.message }}</span>
                <span class="mt-1 block truncate text-emerald-700/70">{{ message.metadata.url }}</span>
              </a>
              <template v-if="message.message_type === 'image'">
                <button
                  v-for="(attachmentUrl, attachmentIndex) in messageAttachments(message)"
                  :key="`lightbox-link-${attachmentUrl}`"
                  type="button"
                  class="mt-2 mr-3 inline-flex text-[14px] font-bold text-primary underline-offset-4 hover:underline"
                  @click="openImageLightbox(messageAttachments(message), attachmentIndex)"
                >
                  查看大图
                </button>
              </template>
              <a
                v-else
                v-for="attachmentUrl in messageAttachments(message)"
                :key="`link-${attachmentUrl}`"
                class="mt-2 inline-flex text-[14px] font-bold text-primary underline-offset-4 hover:underline"
                :href="attachmentUrl"
                target="_blank"
                rel="noreferrer"
              >
                查看附件
              </a>
            </article>
          </div>
          <div
            v-if="selectedCustomerTyping?.active"
            class="mt-3 inline-flex items-center gap-1.5 rounded-full border border-emerald-200 bg-emerald-50 px-3 py-1.5 text-[14px] font-bold text-emerald-700"
          >
            <span>{{ selectedCustomerTyping.displayName || '客户' }} 正在输入</span>
            <span class="flex gap-0.5">
              <span class="size-1 animate-pulse rounded-full bg-emerald-500"></span>
              <span class="size-1 animate-pulse rounded-full bg-emerald-500 [animation-delay:120ms]"></span>
              <span class="size-1 animate-pulse rounded-full bg-emerald-500 [animation-delay:240ms]"></span>
            </span>
          </div>
        </div>

      </CardContent>

      <form v-if="canEdit" class="customer-service-reply-form grid max-h-full min-w-0 shrink-0 grid-rows-[minmax(0,1fr)_auto] gap-2 border-t p-2 sm:p-3" @submit.prevent="emit('send-reply')">
        <Textarea
          v-model="replyModel"
          class="customer-service-reply-input resize-none overflow-y-auto"
          aria-label="回复内容"
          placeholder="输入回复内容…"
          @input="emit('typing-input')"
          @paste="handleReplyPaste"
          @keydown="handleReplyKeydown"
        />
        <div class="flex min-w-0 items-center justify-between gap-2">
          <DropdownMenu :modal="false">
            <DropdownMenuTrigger as-child>
              <Button type="button" variant="outline" class="customer-service-reply-action h-11 gap-2" :disabled="replying" :aria-busy="attachmentUploading" aria-label="附件与链接" title="附件与链接">
                <LoaderCircle v-if="attachmentUploading" class="size-4 animate-spin" />
                <Paperclip v-else class="size-4" />
                <span class="customer-service-reply-action-label">附件与链接</span>
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent
              side="top"
              :side-offset="8"
              class="w-48 *:data-[slot=dropdown-menu-item]:min-h-11 *:data-[slot=dropdown-menu-item]:gap-2 *:data-[slot=dropdown-menu-item]:px-3"
            >
              <DropdownMenuItem :disabled="attachmentUploading" @select="imagePickerOpen = true">
                <ImagePlus class="size-4" />
                媒体库图片
              </DropdownMenuItem>
              <DropdownMenuItem :disabled="attachmentUploading" @select="openLocalImagePicker">
                <ImagePlus class="size-4" />
                本地图片
              </DropdownMenuItem>
              <DropdownMenuSeparator />
              <DropdownMenuItem :disabled="attachmentUploading" @select="videoPickerOpen = true">
                <Video class="size-4" />
                媒体库视频
              </DropdownMenuItem>
              <DropdownMenuItem :disabled="attachmentUploading" @select="openLocalVideoPicker">
                <Video class="size-4" />
                本地视频
              </DropdownMenuItem>
              <DropdownMenuSeparator />
              <DropdownMenuItem :disabled="attachmentUploading || !customerOrders.length" @select="orderPickerOpen = true">
                <ShoppingCart class="size-4" />
                订单
              </DropdownMenuItem>
              <DropdownMenuItem @select="productPickerOpen = true">
                <Link2 class="size-4" />
                产品链接
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
          <Button type="submit" class="customer-service-reply-action h-11 gap-2 px-4" :disabled="replying || !replyModel.trim()" :aria-busy="replying" aria-label="发送回复" title="发送回复">
            <LoaderCircle v-if="replying" class="size-4 animate-spin" />
            <Send v-else class="size-4" />
            <span class="customer-service-reply-action-label">发送回复</span>
          </Button>
        </div>
      </form>

      <MediaAssetPickerDialog
        v-model:open="imagePickerOpen"
        media-type="image"
        @select="handleImageSelect"
      />
      <MediaAssetPickerDialog
        v-model:open="videoPickerOpen"
        media-type="video"
        @select="handleVideoSelect"
      />
      <GalleryProductPickerDialog
        v-model:open="productPickerOpen"
        @select="handleProductSelect"
      />
      <CustomerServiceOrderPickerDialog
        v-model:open="orderPickerOpen"
        :orders="customerOrders"
        @select="handleOrderSelect"
      />

      <input ref="imageFileInput" class="hidden" type="file" accept="image/*" capture="environment" @change="handleLocalImageUpload" />
      <input ref="videoFileInput" class="hidden" type="file" accept="video/*" capture="environment" @change="handleLocalVideoUpload" />
    </template>

    <div v-else class="flex h-full min-h-0 flex-col items-center justify-center p-8 text-center text-muted-foreground">
      <Headset class="mb-3 size-10 opacity-50" />
      <h2 class="text-sm font-black text-foreground">选择一个客户会话</h2>
      <p class="mt-2 max-w-sm text-[14px] leading-6">
        左侧每个卡片是一条独立 Public Chat 会话。客户之间不会共用消息窗口。
      </p>
    </div>
  </Card>

  <Teleport to="body">
    <div
      v-if="lightboxOpen"
      data-admin-chat-image-preview-overlay
      class="fixed inset-0 z-[100] flex items-center justify-center bg-black/90 p-4 sm:p-8"
      role="dialog"
      aria-modal="true"
      aria-label="客服图片预览"
      @click.self="closeImageLightbox"
      @wheel.prevent="handleLightboxWheel"
    >
      <div data-admin-chat-image-preview-surface class="flex max-h-full w-full max-w-7xl flex-col items-center gap-4">
        <div class="flex w-full shrink-0 items-center justify-between gap-3 text-white">
          <span class="text-sm font-bold tabular-nums">{{ lightboxIndex + 1 }} / {{ lightboxImages.length }}</span>
          <div class="flex items-center gap-2">
            <Button type="button" variant="ghost" size="icon" class="text-white hover:bg-white/15 hover:text-white" aria-label="缩小图片" title="缩小图片" @click="zoomOut">
              <ZoomOut class="size-4" />
            </Button>
            <span class="min-w-12 text-center text-[14px] font-bold tabular-nums">{{ lightboxZoom }}%</span>
            <Button type="button" variant="ghost" size="icon" class="text-white hover:bg-white/15 hover:text-white" aria-label="放大图片" title="放大图片" @click="zoomIn">
              <ZoomIn class="size-4" />
            </Button>
            <Button type="button" variant="ghost" size="icon" class="text-white hover:bg-white/15 hover:text-white" aria-label="旋转图片" title="旋转图片" @click="rotateImage">
              <RotateCw class="size-4" />
            </Button>
            <Button type="button" variant="close" size="icon" aria-label="关闭图片预览" title="关闭图片预览" @click="closeImageLightbox">
              <X class="size-3.5" />
            </Button>
          </div>
        </div>

        <div class="relative flex min-h-0 w-full flex-1 items-center justify-center overflow-hidden">
          <Button
            v-if="lightboxImages.length > 1"
            type="button"
            variant="ghost"
            size="icon"
            class="absolute left-0 z-10 size-10 rounded-full bg-black/35 text-white hover:bg-black/60 hover:text-white sm:left-2"
            aria-label="上一张图片"
            title="上一张图片"
            @click="showPreviousImage"
          >
            <ChevronLeft class="size-6" />
          </Button>
          <img
            v-if="lightboxImages[lightboxIndex]"
            :src="lightboxImages[lightboxIndex]"
            alt="客服图片大图"
            class="max-h-[calc(100vh-10rem)] max-w-[calc(100vw-6rem)] select-none object-contain transition-transform duration-150 sm:max-w-[calc(100vw-10rem)]"
            :style="{ transform: `scale(${lightboxZoom / 100}) rotate(${lightboxRotation}deg)` }"
            draggable="false"
          />
          <Button
            v-if="lightboxImages.length > 1"
            type="button"
            variant="ghost"
            size="icon"
            class="absolute right-0 z-10 size-10 rounded-full bg-black/35 text-white hover:bg-black/60 hover:text-white sm:right-2"
            aria-label="下一张图片"
            title="下一张图片"
            @click="showNextImage"
          >
            <ChevronRight class="size-6" />
          </Button>
            </div>
          </div>
          <Button
            v-if="messages.length && !isNearBottom"
            type="button"
            variant="secondary"
            size="sm"
            class="sticky bottom-0 left-1/2 z-20 mt-3 -translate-x-1/2 rounded-full border shadow-sm"
            @click="scrollMessagesToBottom(true)"
          >
            跳到最新消息
          </Button>
        </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import {
	ArrowRightLeft,
  ChevronLeft,
	ChevronRight,
  Headset,
  Info,
  ImagePlus,
  Link2,
  LoaderCircle,
  MessageCircleOff,
  Package,
  Paperclip,
	Send,
	ShoppingCart,
	RotateCw,
	Video,
	X,
	ZoomIn,
	ZoomOut,
} from '@lucide/vue'
import AdminStatusBadge from '@/components/admin/AdminStatusBadge.vue'
import GalleryProductPickerDialog from '@/components/admin/gallery/GalleryProductPickerDialog.vue'
import MediaAssetPickerDialog from '@/components/admin/media/MediaAssetPickerDialog.vue'
import CustomerServiceOrderPickerDialog from '@/components/admin/customer-service/CustomerServiceOrderPickerDialog.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { useBodyScrollLock } from 'reka-ui'
import { useConversationAttachmentUploadWithinCurrentAuthorizedConversation } from '@/composables/customerService/useConversationAttachmentUploadWithinCurrentAuthorizedConversation'
import { useAuthStore } from '@/stores/auth'
import { assetTitle } from '@/lib/mediaPresentation'
import { getProductThumbnail } from '@/lib/productMedia'
import { toast } from 'vue-sonner'
import {
  agentDisplayName,
  assigneeName,
  configOptionRows,
  configProduct,
  configSelection,
  formatDate,
  formatOrderTotal,
  formatProductPrice,
  isConfigConfirmMessage,
  isOrderMessage,
  isProductMessage,
  isVideoMessage,
  orderItems,
  orderPayload,
  productPayload,
  videoPayload,
} from '@/lib/customerServicePresentation'
import type { MediaAsset } from '@/api/media'
import type { ProductRecord } from '@/modules/product/productEditorTypes'
import type {
  AssignableAgent,
  CustomerContext,
  CustomerConversation,
  CustomerConversationMessage,
  CustomerOrderItem,
  CustomerServiceSendMessagePayload,
  CustomerTypingState,
} from '@/modules/customer-service/customerServiceTypes'

interface MediaAssetSelection {
  url: string
  image: MediaAsset
  asset: MediaAsset
}

const props = withDefaults(defineProps<{
  selectedConversation?: CustomerConversation | null
  customerContext?: CustomerContext | null
  messages?: CustomerConversationMessage[]
  messagesLoading?: boolean
  messagesError?: string | null
  messageReadReceiptError?: string | null
  selectedCustomerTyping?: CustomerTypingState | null
  assignableAgents?: AssignableAgent[]
  transferTo?: string
  replyMessage?: string
  transferring?: boolean
  replying?: boolean
  canEdit?: boolean
}>(), {
  selectedConversation: null,
  customerContext: null,
  messages: () => [],
  messagesLoading: false,
  messagesError: null,
  messageReadReceiptError: null,
  selectedCustomerTyping: null,
  assignableAgents: () => [],
  transferTo: '',
  replyMessage: '',
  transferring: false,
  replying: false,
  canEdit: false,
})

const emit = defineEmits<{
  (event: 'update:transferTo', value: string): void
  (event: 'update:replyMessage', value: string): void
  (event: 'transfer'): void
  (event: 'send-reply'): void
  (event: 'send-message', payload: CustomerServiceSendMessagePayload): void
  (event: 'open-context'): void
  (event: 'refresh-messages'): void
  (event: 'typing-input'): void
}>()

const imagePickerOpen = ref(false)
const videoPickerOpen = ref(false)
const productPickerOpen = ref(false)
const orderPickerOpen = ref(false)
const imageFileInput = ref<HTMLInputElement | null>(null)
const videoFileInput = ref<HTMLInputElement | null>(null)
const { attachmentUploading, uploadAttachmentForCurrentConversation } = useConversationAttachmentUploadWithinCurrentAuthorizedConversation(() => props.selectedConversation?.id)
const lightboxOpen = ref(false)
const lightboxBodyScrollLock = useBodyScrollLock(false)
const lightboxImages = ref<string[]>([])
const lightboxIndex = ref(0)
const lightboxZoom = ref(100)
const lightboxRotation = ref(0)
const authStore = useAuthStore()
const messageContainerRef = ref<HTMLElement | null>(null)
const isNearBottom = ref(true)
let messageScrollInitialized = false

const customerOrders = computed<CustomerOrderItem[]>(() => (
  Array.isArray(props.customerContext?.orders?.items)
    ? props.customerContext?.orders?.items
    : []
))

const transferModel = computed<string>({
  get: () => props.transferTo,
  set: (value: string) => emit('update:transferTo', value),
})

const hasAssignableAgents = computed(() => props.assignableAgents.length > 0)

const replyModel = computed<string>({
  get: () => props.replyMessage,
  set: (value: string) => emit('update:replyMessage', value),
})

const updateNearBottom = (): void => {
  const container = messageContainerRef.value
  if (!container) return
  isNearBottom.value = container.scrollHeight - container.scrollTop - container.clientHeight <= 96
}

const handleMessageScroll = (): void => {
  updateNearBottom()
}

const scrollMessagesToBottom = async (smooth = false): Promise<void> => {
  await nextTick()
  const container = messageContainerRef.value
  if (!container) return
  container.scrollTo({ top: container.scrollHeight, behavior: smooth ? 'smooth' : 'auto' })
  isNearBottom.value = true
}

const handleMessageMediaLoad = (): void => {
  if (isNearBottom.value) void scrollMessagesToBottom()
}

watch(
  [() => props.selectedConversation?.id, () => props.messages.length],
  async ([conversationID, messageCount], previous) => {
    const [previousConversationID, previousMessageCount] = previous || []
    const conversationChanged = String(conversationID || '') !== String(previousConversationID || '')
    const messageCountChanged = Number(messageCount || 0) !== Number(previousMessageCount || 0)
    if (conversationChanged) {
      messageScrollInitialized = false
      isNearBottom.value = true
    }
    if (conversationChanged || messageCountChanged) {
      await nextTick()
      if (conversationChanged || !messageScrollInitialized || isNearBottom.value) {
        await scrollMessagesToBottom()
      }
      messageScrollInitialized = true
      updateNearBottom()
    }
  },
)

const messageAttachments = (message: CustomerConversationMessage): string[] => {
  const attachments = Array.isArray(message?.attachments)
    ? message.attachments
    : (message?.attachment_url ? [message.attachment_url] : [])
  const unique = new Set<string>()
  attachments.forEach((value) => {
    const attachment = String(value || '').trim()
    if (attachment) unique.add(attachment)
  })
  return Array.from(unique)
}

const resetLightbox = (): void => {
  lightboxImages.value = []
  lightboxIndex.value = 0
  lightboxZoom.value = 100
  lightboxRotation.value = 0
}

const openImageLightbox = (images: string[], index = 0): void => {
  const normalizedImages = images.map((image) => String(image || '').trim()).filter(Boolean)
  if (!normalizedImages.length) return
  lightboxImages.value = normalizedImages
  lightboxIndex.value = Math.min(Math.max(index, 0), normalizedImages.length - 1)
  lightboxZoom.value = 100
  lightboxRotation.value = 0
  lightboxOpen.value = true
}

const closeImageLightbox = (): void => {
  lightboxOpen.value = false
}

const showPreviousImage = (): void => {
  if (lightboxImages.value.length < 2) return
  lightboxIndex.value = (lightboxIndex.value - 1 + lightboxImages.value.length) % lightboxImages.value.length
  lightboxZoom.value = 100
  lightboxRotation.value = 0
}

const showNextImage = (): void => {
  if (lightboxImages.value.length < 2) return
  lightboxIndex.value = (lightboxIndex.value + 1) % lightboxImages.value.length
  lightboxZoom.value = 100
  lightboxRotation.value = 0
}

const zoomIn = (): void => {
  lightboxZoom.value = Math.min(300, lightboxZoom.value + 25)
}

const zoomOut = (): void => {
  lightboxZoom.value = Math.max(50, lightboxZoom.value - 25)
}

const rotateImage = (): void => {
  lightboxRotation.value = (lightboxRotation.value + 90) % 360
}

const handleLightboxWheel = (event: WheelEvent): void => {
  if (event.deltaY < 0) zoomIn()
  if (event.deltaY > 0) zoomOut()
}

const handleLightboxKeydown = (event: KeyboardEvent): void => {
  if (!lightboxOpen.value) return
  if (event.key === 'Escape') closeImageLightbox()
  else if (event.key === 'ArrowLeft') showPreviousImage()
  else if (event.key === 'ArrowRight') showNextImage()
  else if (event.key === '+' || event.key === '=') zoomIn()
  else if (event.key === '-' || event.key === '_') zoomOut()
  else if (event.key.toLowerCase() === 'r') rotateImage()
}

watch(lightboxOpen, (open) => {
  lightboxBodyScrollLock.value = open
  if (typeof document === 'undefined') return
  if (open) {
    document.addEventListener('keydown', handleLightboxKeydown)
  } else {
    document.removeEventListener('keydown', handleLightboxKeydown)
    resetLightbox()
  }
})

onBeforeUnmount(() => {
  lightboxBodyScrollLock.value = false
  if (typeof document === 'undefined') return
  document.removeEventListener('keydown', handleLightboxKeydown)
})

const toPositiveNumber = (value: unknown): number | null => {
  const parsed = Number(value || 0)
  return Number.isFinite(parsed) && parsed > 0 ? parsed : null
}

const buildProductPath = (slug: string): string => {
  const normalized = String(slug || '').trim()
  return normalized ? `/products/${encodeURIComponent(normalized)}` : ''
}

const buildProductMessageMetadata = (product: ProductRecord) => {
  const thumbnail = getProductThumbnail(product)
  const slug = String(product?.slug || '').trim()
  const priceValue = Number(product?.price_decimal ?? 0)
  const normalizedPriceValue = Number.isFinite(priceValue) ? priceValue : 0
  const currency = String(product?.currency || '').trim().toUpperCase()

  return {
    kind: 'product_reference',
    product_id: toPositiveNumber(product?.id),
    title: String(product?.name || 'Product').trim(),
    slug,
    sku: String(product?.sku || '').trim(),
    url: String(product?.url || buildProductPath(slug)).trim(),
    thumbnail: String(thumbnail?.src || '').trim(),
    price: currency ? `${currency} ${normalizedPriceValue.toFixed(2)}` : (normalizedPriceValue > 0 ? normalizedPriceValue.toFixed(2) : ''),
    price_value: normalizedPriceValue,
  }
}

const buildOrderMessageMetadata = (order: CustomerOrderItem) => {
  const total = Number(order?.total_amount || 0)
  const normalizedTotal = Number.isFinite(total) ? total : 0
  const orderNumber = String(order?.order_number || order?.id || '').trim()
  const items = Array.isArray(order?.items) ? order.items : []
  const normalizedItemCount = Number.isFinite(Number(order?.item_count || items.length || 0))
    ? Number(order?.item_count || items.length || 0)
    : items.length

  return {
    order_number: orderNumber,
    title: orderNumber ? `Order #${orderNumber}` : 'Order',
    status: String(order?.status || '').trim(),
    payment_status: String(order?.payment_status || '').trim(),
    shipping_status: String(order?.shipping_status || '').trim(),
    total: normalizedTotal,
    currency: String(order?.currency || '').trim().toUpperCase(),
    url: String(order?.url || '').trim(),
    thumbnail: String(order?.thumbnail || '').trim(),
    item_count: normalizedItemCount,
    items,
    note: 'Customer asked staff to confirm this order and its purchased configuration.',
  }
}

const buildMediaMessageMetadata = (selection: MediaAssetSelection, mediaType: 'image' | 'video') => ({
  kind: `${mediaType}_reference`,
  title: assetTitle(selection.asset),
  url: selection.url,
  media_type: mediaType,
})

const createMediaSelection = (asset: MediaAsset, url: string): MediaAssetSelection => ({
  url,
  image: asset,
  asset,
})

const sendStructuredMessage = (payload: CustomerServiceSendMessagePayload): void => {
  if (!props.selectedConversation || props.replying) return
  emit('send-message', payload)
}

const sendMediaSelection = (selection: MediaAssetSelection, mediaType: 'image' | 'video'): void => {
  const url = String(selection.url || selection.asset?.url || selection.asset?.access_url || '').trim()
  if (!url) {
    toast.error('附件缺少可用地址，无法发送')
    return
  }

  sendStructuredMessage({
    message: mediaType === 'image' ? '[图片]' : '[视频]',
    messageType: mediaType,
    metadata: buildMediaMessageMetadata(createMediaSelection(selection.asset, url), mediaType),
    attachmentUrl: url,
    attachments: [url],
    toastLabel: mediaType === 'image' ? '图片已发送' : '视频已发送',
  })
}

const handleImageSelect = (selection: MediaAssetSelection): void => {
  imagePickerOpen.value = false
  sendMediaSelection(selection, 'image')
}

const handleVideoSelect = (selection: MediaAssetSelection): void => {
  videoPickerOpen.value = false
  sendMediaSelection(selection, 'video')
}

const handleProductSelect = (product: ProductRecord): void => {
  productPickerOpen.value = false
  const metadata = buildProductMessageMetadata(product)
  sendStructuredMessage({
    message: metadata.title || 'Product',
    messageType: 'product',
    metadata,
    toastLabel: '产品链接已发送',
  })
}

const handleOrderSelect = (order: CustomerOrderItem): void => {
  orderPickerOpen.value = false
  const metadata = buildOrderMessageMetadata(order)
  sendStructuredMessage({
    message: metadata.title || 'Order',
    messageType: 'order',
    metadata,
    toastLabel: '订单已发送',
  })
}

const openLocalImagePicker = (): void => {
  if (props.replying || attachmentUploading.value) return
  imageFileInput.value?.click()
}

const openLocalVideoPicker = (): void => {
  if (props.replying || attachmentUploading.value) return
  videoFileInput.value?.click()
}

const sendUploadedAttachment = async (file: File, mediaType: 'image' | 'video'): Promise<void> => {
  if (!props.selectedConversation || props.replying || attachmentUploading.value) return
  const uploadConversationId = props.selectedConversation.id
  const asset = await uploadAttachmentForCurrentConversation(file, mediaType)
  if (asset && !props.replying && String(props.selectedConversation?.id) === String(uploadConversationId)) {
    const uploadedMediaType = asset.media_type === 'video' ? 'video' : 'image'
    sendMediaSelection(createMediaSelection(asset, String(asset.url)), uploadedMediaType)
  }
}

const handleReplyPaste = async (event: ClipboardEvent): Promise<void> => {
  if (!props.selectedConversation || props.replying || attachmentUploading.value) return
  const clipboardItems = Array.from(event.clipboardData?.items || [])
  const imageItem = clipboardItems.find((item) => item.kind === 'file' && item.type.startsWith('image/'))
  const imageFile = imageItem?.getAsFile()
  if (!imageFile) return

  event.preventDefault()
  await sendUploadedAttachment(imageFile, 'image')
}

const handleReplyKeydown = (event: KeyboardEvent): void => {
  if (event.key !== 'Enter' || event.isComposing || event.shiftKey) return
  if (!props.selectedConversation || props.replying || attachmentUploading.value || !replyModel.value.trim()) return

  // Enter and Ctrl/Cmd+Enter send; Shift+Enter remains available for a newline.
  event.preventDefault()
  emit('send-reply')
}

const handleLocalImageUpload = async (event: Event): Promise<void> => {
  const input = event.currentTarget as HTMLInputElement | null
  const file = input?.files?.[0]
  if (input) input.value = ''
  if (!file) return
  await sendUploadedAttachment(file, 'image')
}

const handleLocalVideoUpload = async (event: Event): Promise<void> => {
  const input = event.currentTarget as HTMLInputElement | null
  const file = input?.files?.[0]
  if (input) input.value = ''
  if (!file) return
  await sendUploadedAttachment(file, 'video')
}
</script>

<style scoped>
.customer-service-conversation-detail {
  container-name: customer-service-conversation;
  container-type: size;
}

.customer-service-reply-input {
  min-height: clamp(2.75rem, 11cqh, 4rem);
  max-height: clamp(2.75rem, 38cqh, 12rem);
}

@media (width >= 64rem) {
  .customer-service-reply-input {
    min-height: clamp(2.75rem, 19cqh, 6rem);
  }
}

@container customer-service-conversation (max-height: 12rem) {
  .customer-service-reply-form {
    grid-template-columns: minmax(0, 1fr) auto;
    grid-template-rows: auto;
    align-items: end;
    padding-block: 0.375rem;
  }

  .customer-service-reply-input {
    height: 2.75rem;
    min-height: 0;
  }

  .customer-service-reply-action {
    inline-size: 2.75rem;
    padding-inline: 0;
  }

  .customer-service-reply-action-label {
    display: none;
  }
}
</style>

