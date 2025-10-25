<script lang="ts">
  // import logo from './assets/images/logo-universal.png'
  import { GetFiles, Run, SelectSavePath } from "../wailsjs/go/main/App.js";
  import { main } from "../wailsjs/go/models";
  import FileList from "./FileList.svelte";
  import { files, FileInfo } from "./state.svelte.js";

  let errors: any[] = $state([]);

  async function add_files(e: MouseEvent): Promise<void> {
    if (e.button != 0) {
      return;
    }
    errors.length = 0;

    let selected = [];
    try {
      selected = await GetFiles();
    } catch (errs: any) {
      errors = errs;
      return;
    }

    for (const path of selected) {
      if (!files.find((file) => file.path === path)) {
        files.push(new FileInfo(path));
      }
    }

    // GetFiles().then(
    //   (selected) => {
    //     if (!selected) {
    //       return;
    //     }

    //     for (const path of selected) {
    //       if (!files.find((file) => file.path === path)) {
    //         files.push(new FileInfo(path));
    //       }
    //     }
    //   },
    //   (errs) => {
    //     errors = errs;
    //   }
    // );
  }

  async function run(e: MouseEvent): Promise<void> {
    if (e.button != 0) {
      return;
    }

    let save_path = "";
    try {
      save_path = await SelectSavePath();
    } catch (e: any) {
      errors = [e];
      return;
    }
    if (!save_path) {
      return;
    }

    errors.length = 0;
    let file_infos = files.map((file) => new main.FileInfo(file));
    try {
      await Run(file_infos, save_path);
    } catch (errs: any) {
      errors = errs;
      return;
    }

    files.length = 0;
  }
</script>

<main>
  <div>
    <div>
      <button onmousedown={add_files} class="btn"> Add files </button>
      <button onmousedown={run} class="btn" disabled={files.length === 0}
        >Run</button
      >
    </div>
    <div
      class="error"
      style:display={errors.length === 0 ? "none" : "div"}
    ></div>
  </div>
  <div>
    <FileList {files} />
  </div>
</main>

<style>
  main {
    padding-top: 1rem;
  }

  .btn {
    cursor: pointer;
  }
</style>
