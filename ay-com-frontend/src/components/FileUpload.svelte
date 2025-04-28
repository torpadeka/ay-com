<script lang="ts">
    export let label: string;
    export let accept: string = "";
    export let file: File | null = null;
    export let required: boolean = false;
  
    function handleFileChange(event: Event) {
      const input = event.target as HTMLInputElement;
      if (input.files && input.files.length > 0) {
        file = input.files[0];
      } else {
        file = null;
      }
    }
  </script>
  
  <div class="form-group">
    <span>{label}{required ? " *" : ""}</span>
    <input
      type="file"
      {accept}
      {required}
      on:change={handleFileChange}
    />
    {#if file}
      <p class="file-info">Selected file: {file.name}</p>
    {/if}
  </div>
  
  <style lang="scss">
    .form-group {
      display: flex;
      flex-direction: column;
      gap: 0.5rem;
  
      span {
        font-weight: 500;
      }
  
      input {
        padding: 0.8em;
        border: 1px solid #ccc;
        border-radius: 4px;
        font-size: 1rem;
      }
  
      .file-info {
        font-size: 0.9rem;
        color: #555;
      }
    }
  </style>