<script lang="ts">
    export let label: string = "Submit";
    export let loading: boolean = false;
  </script>
  
  <button type="submit" disabled={loading} class:loading>
    {#if loading}
      <span>Loading...</span>
    {:else}
      {label}
    {/if}
  </button>
  
  <style lang="scss">
    button {
      padding: 0.8em 1.5em;
      background-color: #007bff;
      color: white;
      border: none;
      border-radius: 4px;
      font-size: 1rem;
      cursor: pointer;
      transition: background-color 0.3s;
  
      &:hover {
        background-color: #0056b3;
      }
  
      &:disabled {
        opacity: 0.7;
        cursor: not-allowed;
      }
    }
  
    .loading {
      opacity: 0.7;
      cursor: not-allowed;
    }
  </style>