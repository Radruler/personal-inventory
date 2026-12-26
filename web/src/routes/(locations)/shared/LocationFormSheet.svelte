<script lang="ts">
  // Create (POST /api/locations, with a parent picker) or edit (PATCH name,
  // code, kind, notes) a location. Re-parenting is a move, not an edit.
  import { untrack } from 'svelte';
  import { api, ApiError, unwrap, type LocationDetail, type LocationNode } from '$lib/api/client';
  import Button from '$lib/components/Button.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import Sheet from '$lib/components/Sheet.svelte';
  import { errorMessage, LOCATION_KIND_LABEL } from '$lib/components/format';
  import { LOCATION_KIND_ICON } from '$lib/components/icons';
  import { parentOptions, suggestChildKind, type LocationKind } from '$lib/components/locationTree';
  import { findNode, nextCode } from './places';
  import { createAndReload, invalidateTree, loadTree, tree } from './store.svelte';

  let {
    open = $bindable(false),
    location = null,
    parent = null,
    onsaved
  }: {
    open?: boolean;
    /** Edit this location; null = create. */
    location?: Pick<LocationDetail, 'id' | 'code' | 'name' | 'kind' | 'notes'> | null;
    /** Default parent id for create. */
    parent?: string | null;
    onsaved?: (id: string) => void;
  } = $props();

  const uid = $props.id();
  const kinds: LocationKind[] = ['site', 'room', 'unit', 'shelf', 'container'];
  /** Kinds that usually carry a printed label; the others hide the code field. */
  const LABELLED = new Set<LocationKind>(['unit', 'shelf', 'container']);
  /** Places (site/room/unit) cannot sit inside holders (shelf/container); the server enforces it. */
  const PLACES = new Set<LocationKind>(['site', 'room', 'unit']);
  const HOLDERS = new Set<LocationKind>(['shelf', 'container']);
  const NAME_HINT: Record<LocationKind, string> = {
    site: 'Home',
    room: 'Bedroom',
    unit: 'Storage unit 2',
    shelf: 'Closet top shelf',
    container: 'Winter coats'
  };

  let name = $state('');
  let code = $state('');
  let kind = $state<LocationKind>('container');
  let notes = $state('');
  let parentId = $state('');
  let busy = $state(false);
  let error = $state('');
  /** The code is our suggestion, not typed: switching kind may replace or clear it. */
  let codeAuto = $state(false);
  /** The owner picked the kind; changing "Inside" no longer re-suggests it. */
  let kindTouched = $state(false);
  /** Show the code field for a kind that normally has none. */
  let codeWanted = $state(false);

  /** Example code per kind (only boxes get a suggested next code: `nextCode` continues the box series). */
  const CODE_HINT: Partial<Record<LocationKind, string>> = { unit: 'U2', shelf: 'S-3', container: 'B-014' };

  function suggestCode() {
    if (!location && kind === 'container' && (!code || codeAuto) && tree.loaded) {
      code = nextCode(tree.roots);
      codeAuto = true;
    }
  }

  $effect(() => {
    if (!open) return;
    untrack(() => {
      error = '';
      void loadTree();
      kindTouched = false;
      codeWanted = false;
      codeAuto = false;
      if (location) {
        name = location.name;
        code = location.code ?? '';
        kind = location.kind;
        notes = location.notes ?? '';
      } else {
        parentId = parent ?? '';
        const p = findNode(tree.roots, parent);
        kind = suggestChildKind(p?.kind ?? null);
        name = '';
        notes = '';
        code = '';
        suggestCode();
      }
    });
  });

  // When the tree arrives after opening a create form, fill the code suggestion.
  $effect(() => {
    if (open && !location && tree.loaded && !code) untrack(suggestCode);
  });

  const parents = $derived(
    parentOptions(tree.roots).map((p) => ({ ...p, kind: findNode(tree.roots, p.id)?.kind ?? null }))
  );
  const parentNode = $derived<LocationNode | null>(findNode(tree.roots, parentId));
  const showCode = $derived(LABELLED.has(kind) || codeWanted || !!code.trim());
  const badParent = $derived(!!parentNode && PLACES.has(kind) && HOLDERS.has(parentNode.kind));

  function onkind(k: LocationKind) {
    kind = k;
    kindTouched = true;
    if (location) return;
    if (k === 'container') suggestCode();
    else if (codeAuto) {
      code = '';
      codeAuto = false;
    }
  }

  function onparent(id: string) {
    parentId = id;
    if (location || kindTouched) return;
    onkind(suggestChildKind(findNode(tree.roots, id)?.kind ?? null));
    kindTouched = false;
  }

  function friendly(e: unknown): string {
    if (e instanceof ApiError && e.status === 409) return errorMessage(e).replace(/^location code/, 'Label code') + '. Pick another code.';
    return errorMessage(e);
  }

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    if (!name.trim()) {
      error = 'Name is required';
      return;
    }
    if (badParent) {
      error = `A ${LOCATION_KIND_LABEL[kind].toLowerCase()} can't go inside a ${LOCATION_KIND_LABEL[parentNode!.kind].toLowerCase()}.`;
      return;
    }
    busy = true;
    error = '';
    try {
      let id: string;
      if (location) {
        const body = {
          name: name.trim(),
          code: code.trim() || null,
          kind,
          notes: notes.trim() || null
        };
        const res = unwrap(await api.PATCH('/api/locations/{id}', { params: { path: { id: location.id } }, body }));
        id = res.id;
        invalidateTree();
      } else {
        id = await createAndReload({
          name: name.trim(),
          kind,
          code: code.trim() || null,
          parent: parentId || null,
          notes: notes.trim() || null
        });
      }
      open = false;
      onsaved?.(id);
    } catch (err) {
      error = friendly(err);
    } finally {
      busy = false;
    }
  }
</script>

<Sheet bind:open title={location ? 'Edit location' : 'New location'} side="auto">
  <form id="{uid}-f" class="form" onsubmit={submit}>
    <div class="field">
      <span id="{uid}-kind">Kind</span>
      <div class="seg" role="radiogroup" aria-labelledby="{uid}-kind">
        {#each kinds as k (k)}
          <button type="button" role="radio" aria-checked={kind === k} class:on={kind === k} onclick={() => onkind(k)}>
            <Icon name={LOCATION_KIND_ICON[k]} size={20} />
            <span>{LOCATION_KIND_LABEL[k]}</span>
          </button>
        {/each}
      </div>
    </div>
    <label>
      <span>Name</span>
      <input bind:value={name} required autocomplete="off" placeholder={NAME_HINT[kind]} />
    </label>
    {#if showCode}
      <label>
        <span>Label code <small class="muted">(optional)</small></span>
        <input
          bind:value={code}
          oninput={() => (codeAuto = false)}
          class="mono"
          autocomplete="off"
          autocapitalize="characters"
          spellcheck="false"
          placeholder={CODE_HINT[kind] ?? 'B-014'}
        />
        <small class="muted hint">A short ID printed large on the box label. Search for it or scan the label's QR code to open this place.</small>
      </label>
    {:else}
      <button type="button" class="link" onclick={() => (codeWanted = true)}>
        <Icon name="plus" size={16} /> Add a label code
      </button>
    {/if}
    {#if !location}
      <label>
        <span>Inside</span>
        <select value={parentId} onchange={(e) => onparent(e.currentTarget.value)}>
          <option value="">Nothing (top level)</option>
          {#each parents as p (p.id)}
            <option value={p.id} disabled={PLACES.has(kind) && !!p.kind && HOLDERS.has(p.kind)}
              >{' '.repeat(p.depth * 2)}{p.label}</option
            >
          {/each}
        </select>
        {#if badParent}
          <small class="err">A {LOCATION_KIND_LABEL[kind].toLowerCase()} can't go inside a {LOCATION_KIND_LABEL[parentNode!.kind].toLowerCase()}.</small>
        {:else if parentNode}<small class="muted">{parentNode.label}</small>{/if}
      </label>
    {/if}
    <label>
      <span>Notes <small class="muted">(optional)</small></span>
      <textarea bind:value={notes} rows="3"></textarea>
    </label>
    {#if error}<p class="err" role="alert">{error}</p>{/if}
  </form>
  {#snippet footer()}
    <Button variant="ghost" onclick={() => (open = false)}>Cancel</Button>
    <Button variant="primary" type="submit" form="{uid}-f" loading={busy}>{location ? 'Save' : 'Create'}</Button>
  {/snippet}
</Sheet>

<style>
  .form {
    display: grid;
    gap: var(--space-4);
  }
  label,
  .field {
    display: grid;
    gap: var(--space-1);
    font-size: var(--text-sm);
    font-weight: var(--weight-medium);
    min-width: 0;
  }
  input,
  select,
  textarea {
    width: 100%;
    min-height: var(--tap-min);
    padding: var(--space-2) var(--space-3);
    border: var(--border-width) solid var(--color-border-strong);
    border-radius: var(--radius-md);
    background: var(--color-surface);
    font-weight: var(--weight-regular);
    font-size: var(--text-md);
  }
  textarea {
    resize: vertical;
  }
  .hint {
    font-weight: var(--weight-regular);
  }
  .seg {
    display: grid;
    grid-template-columns: repeat(5, 1fr);
    gap: var(--space-1);
    padding: var(--space-1);
    border-radius: var(--radius-md);
    background: var(--color-surface-2);
  }
  .seg button {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: var(--space-0);
    min-width: 0;
    min-height: var(--tap-min);
    padding: var(--space-1) 0;
    border: 0;
    border-radius: var(--radius-sm);
    background: none;
    color: var(--color-text-muted);
    font-size: var(--text-xs);
    font-weight: var(--weight-medium);
    cursor: pointer;
  }
  .seg button.on {
    background: var(--color-surface);
    color: var(--color-accent);
    box-shadow: var(--shadow-sm);
  }
  .link {
    justify-self: start;
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    min-height: var(--tap-min);
    padding: 0;
    border: 0;
    background: none;
    color: var(--color-accent);
    font-size: var(--text-sm);
    font-weight: var(--weight-medium);
    cursor: pointer;
  }
  .err {
    color: var(--color-danger);
    font-size: var(--text-sm);
  }
</style>
