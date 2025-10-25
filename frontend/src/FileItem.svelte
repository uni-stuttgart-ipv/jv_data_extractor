<script lang="ts">
  import { files, FileInfo } from "./state.svelte.js";
  import type { Attachment } from "svelte/attachments";

  interface Props {
    file: FileInfo;
  }

  let { file }: Props = $props();

  let label_editor_visible = $state(false);

  const label_input: Attachment = (/** @type {HtmlInputElement} */ element) => {
    if (label_editor_visible) {
      setTimeout(() => element.focus(), 0);
    }
  };

  function label_editor_show(e: MouseEvent) {
    if (e.button != 0) {
      return;
    }

    label_editor_visible = true;
  }

  function label_editor_hide(e: SubmitEvent) {
    e.preventDefault();
    label_editor_visible = false;
  }

  function remove(e: MouseEvent): void {
    if (e.button != 0) {
      return;
    }

    const idx = files.indexOf(file);
    if (idx === -1) {
      return;
    }

    files.splice(idx, 1);
  }
</script>

<li class="item flex gap-2" title={file.path}>
  {#if !label_editor_visible}
    <div
      class="grow cursor-pointer overflow-x text-nowrap"
      onmousedown={label_editor_show}
      role="button"
      tabindex="0"
    >
      {#if file.label}
      <span>
        {file.label}
      </span>
      {:else}
        <span class="text-grey">
          ({file.path})
        </span>
      {/if}
    </div>
  {:else}
    <div class="grow flex">
      <form onsubmit={label_editor_hide} style="width: 100%;">
        <input
          class="label-input"
          type="text"
          placeholder={file.path}
          bind:value={file.label}
          onblur={() => (label_editor_visible = false)}
          {@attach label_input}
          minlength="1"
        />
      </form>
    </div>
  {/if}
  <div>
    <button type="button" class="btn" onmousedown={remove} title="Remove">
      -
    </button>
  </div>
</li>

<style>
  .item {
    padding-top: 0.25rem 0.25rem 1rem 0.25rem;
    border-radius:4px;
  }

  .item:hover {
    background-color: #234;
  }

  .label-input {
    padding: 0.25rem 0.5rem;
    width: 100%;
  }

  .flex {
    display: flex;
  }

  .gap-2 {
    gap: 2rem;
  }

  .grow {
    flex-grow: 1;
  }

  .cursor-pointer {
    cursor: pointer;
  }

  .btn {
    cursor: pointer;
  }

  .text-grey {
    color: #777;
  }

  .overflow-x {
    overflow-x: auto;
  }

  .text-nowrap {
    text-wrap: nowrap;
  }
</style>
