<script lang="ts">
  import FileItem from "./FileItem.svelte";
    import {FileInfo} from "./state.svelte.js";

  interface Props {
    files: FileInfo[];
  }

  let { files }: Props = $props();
</script>

<div>
  <ul class="list">
    {#each files as file (file)}
      <FileItem {file} />
    {/each}
  </ul>
</div>

<style>
  .list {
    list-style: none;
    padding-left: 10vw;
    padding-right: 10vw;
    overflow-y: auto;
  }
</style>
