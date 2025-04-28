<script lang="ts" generics="T extends string | boolean">
    export let label: string;
    export let type: string = "text";
    export let value: T = (type === "checkbox" ? false : "") as T;
    export let required: boolean = false;
    export let options: string[] = []; // For select inputs
  
    // Ensure type safety for checkbox
    $: if (type === "checkbox" && typeof value !== "boolean") {
      console.warn(`Value for checkbox input "${label}" must be a boolean`);
      value = false as T; // Reset to default boolean value
    }
  </script>
  
  <div class="form-group">
    <div>{label}{required ? " *" : ""}</div>
    {#if type === "select"}
      <select bind:value={value as string} {required}>
        <option value="" disabled selected>Select an option</option>
        {#each options as option}
          <option value={option}>{option}</option>
        {/each}
      </select>
    {:else if type === "checkbox"}
      <input
        type="checkbox"
        bind:checked={value as boolean}
        on:change={() => (value = !value as T)}
      />
    {:else}
      <input {type} bind:value={value as string} {required} />
    {/if}
  </div>
  
  <style lang="scss">
    .form-group {
      display: flex;
      flex-direction: column;
      gap: 0.5rem;
  
      div {
        font-weight: 500;
      }
  
      input,
      select {
        padding: 0.8em;
        border: 1px solid #ccc;
        border-radius: 4px;
        font-size: 1rem;
      }
  
      input[type="checkbox"] {
        width: auto;
      }
    }
  </style>