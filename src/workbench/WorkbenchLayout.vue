<template>
  <div class="workbench-layout">
    <slot name="left" />
    <div class="workbench-main"><slot /></div>
    <slot name="right" />
  </div>
</template>

<style scoped>
.workbench-layout {
  display: flex;
  flex: 1;
  min-height: 0;
  min-width: 0;
}
.workbench-main {
  position: relative;
  flex: 1;
  min-width: 0;
  min-height: 0;
}
</style>
