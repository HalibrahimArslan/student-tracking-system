'use client';

import { useEffect, useId, useMemo, useRef, useState } from 'react';
import type { FieldMetadata } from '@conform-to/react';
import { searchKey } from '@/lib/text';
import { FieldError, Icon } from './ui';

// eslint-disable-next-line @typescript-eslint/no-explicit-any
type ConformField = FieldMetadata<any, any, string[]>;

export type ComboboxOption = { value: string; label: string; hint?: string };

/** Sets a hidden input's value and fires the events Conform validates on. */
function setHiddenValue(input: HTMLInputElement | null, value: string) {
  if (!input || input.value === value) return;
  input.value = value;
  input.dispatchEvent(new Event('input', { bubbles: true }));
  input.dispatchEvent(new Event('change', { bubbles: true }));
}

/**
 * Searchable select (ARIA 1.2 combobox with a listbox popup).
 * Submits the chosen option's `value` under `name`. With `createName`, text that matches no option can be added:
 * `name` is then empty and the typed text is submitted under `createName`.
 */
export function Combobox({
  label,
  field,
  name = field?.name ?? '',
  options,
  defaultValue = typeof field?.initialValue === 'string' ? field.initialValue : undefined,
  error = field?.errors?.[0],
  createName,
  createLabel = (text) => `“${text}” ekle`,
  placeholder = 'Yazarak arayın',
  emptyText = 'Sonuç yok',
  hint,
  className = '',
}: {
  label: string;
  field?: ConformField;
  name?: string;
  options: ComboboxOption[];
  defaultValue?: string;
  error?: string;
  /** Allows adding a new entry; the typed text is submitted under this name. */
  createName?: string;
  createLabel?: (text: string) => string;
  placeholder?: string;
  emptyText?: string;
  hint?: string;
  className?: string;
}) {
  const autoId = useId();
  const inputId = field?.id ?? `field-${name || autoId}`;
  const listId = `${inputId}-list`;
  const errorId = field?.errorId ?? `${inputId}-error`;

  const initial = options.find((o) => o.value === defaultValue);
  const [selected, setSelected] = useState<ComboboxOption | undefined>(initial);
  const [created, setCreated] = useState('');
  const [text, setText] = useState(initial?.label ?? '');
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(0);

  // A server reply can change the default (Conform remounts with a new key); follow it.
  const [seenDefault, setSeenDefault] = useState(defaultValue);
  if (seenDefault !== defaultValue) {
    setSeenDefault(defaultValue);
    const next = options.find((o) => o.value === defaultValue);
    setSelected(next);
    setCreated('');
    setText(next?.label ?? '');
  }

  const valueRef = useRef<HTMLInputElement>(null);
  const createRef = useRef<HTMLInputElement>(null);
  const rootRef = useRef<HTMLDivElement>(null);
  const listRef = useRef<HTMLUListElement>(null);

  const query = searchKey(text);
  const filtered = useMemo(
    () => (query && searchKey(selected?.label ?? '') !== query ? options.filter((o) => searchKey(o.label).includes(query)) : options),
    [options, query, selected],
  );
  const exactMatch = options.find((o) => searchKey(o.label) === query);
  const canCreate = Boolean(createName && text.trim() && !exactMatch);
  // Rows: the filtered options, then the "add" row when creating is possible.
  const rowCount = filtered.length + (canCreate ? 1 : 0);

  useEffect(() => setHiddenValue(valueRef.current, selected?.value ?? ''), [selected]);
  useEffect(() => setHiddenValue(createRef.current, created), [created]);

  // Keep the highlighted row in view while moving with the keyboard.
  useEffect(() => {
    if (open) listRef.current?.querySelector(`[data-index="${active}"]`)?.scrollIntoView({ block: 'nearest' });
  }, [active, open]);

  const choose = (option: ComboboxOption) => {
    setSelected(option);
    setCreated('');
    setText(option.label);
    setOpen(false);
  };

  const create = () => {
    const value = text.trim().replace(/\s+/g, ' ');
    setSelected(undefined);
    setCreated(value);
    setText(value);
    setOpen(false);
  };

  /** Leaving the field: an exact match selects, new text becomes "create" (if allowed), otherwise revert. */
  const commitText = () => {
    setOpen(false);
    if (!text.trim()) {
      setSelected(undefined);
      setCreated('');
      return;
    }
    if (exactMatch) return choose(exactMatch);
    if (createName) return create();
    setText(selected?.label ?? '');
  };

  useEffect(() => {
    if (!open) return;
    const onPointer = (e: PointerEvent) => {
      if (!rootRef.current?.contains(e.target as Node)) commitText();
    };
    document.addEventListener('pointerdown', onPointer);
    return () => document.removeEventListener('pointerdown', onPointer);
  });

  const onKeyDown = (e: React.KeyboardEvent<HTMLInputElement>) => {
    if (e.key === 'ArrowDown') {
      e.preventDefault();
      if (!open) setOpen(true);
      else setActive((a) => Math.min(a + 1, rowCount - 1));
    } else if (e.key === 'ArrowUp') {
      e.preventDefault();
      setActive((a) => Math.max(a - 1, 0));
    } else if (e.key === 'Enter' && open) {
      e.preventDefault();
      if (active < filtered.length) choose(filtered[active]);
      else if (canCreate) create();
    } else if (e.key === 'Escape' && open) {
      e.preventDefault();
      setOpen(false);
      setText(selected?.label ?? created);
    }
  };

  const optionId = (i: number) => `${inputId}-option-${i}`;

  return (
    <div ref={rootRef} className={`relative ${className}`}>
      <label htmlFor={inputId} className="field-label">
        {label}
      </label>
      <div className="relative">
        <input
          id={inputId}
          type="text"
          role="combobox"
          aria-expanded={open}
          aria-controls={listId}
          aria-autocomplete="list"
          aria-activedescendant={open && rowCount ? optionId(active) : undefined}
          aria-invalid={error ? true : undefined}
          aria-describedby={error ? errorId : undefined}
          autoComplete="off"
          className="field pr-10"
          placeholder={placeholder}
          value={text}
          onChange={(e) => {
            setText(e.target.value);
            setActive(0);
            setOpen(true);
          }}
          onFocus={() => setOpen(true)}
          onKeyDown={onKeyDown}
          onBlur={(e) => {
            // Clicking an option moves focus into the list; let the click choose instead of committing here.
            if (!rootRef.current?.contains(e.relatedTarget as Node)) commitText();
          }}
        />
        <button
          type="button"
          tabIndex={-1}
          aria-label={open ? `${label} listesini kapat` : `${label} listesini aç`}
          className="absolute inset-y-0 right-0 flex w-10 items-center justify-center text-muted"
          onClick={() => setOpen((o) => !o)}
        >
          <Icon name="chevronDown" className={`size-4 transition-transform ${open ? 'rotate-180' : ''}`} />
        </button>
      </div>

      <input ref={valueRef} name={name} defaultValue={selected?.value ?? ''} form={field?.formId} hidden />
      {createName ? <input ref={createRef} name={createName} defaultValue="" form={field?.formId} hidden /> : null}

      {open ? (
        <ul
          ref={listRef}
          id={listId}
          role="listbox"
          aria-label={label}
          tabIndex={-1}
          className="absolute top-full right-0 left-0 z-30 mt-1.5 max-h-72 overflow-y-auto rounded-field border border-line bg-surface py-1 shadow-[0_12px_32px_rgba(17,24,39,0.16)]"
        >
          {filtered.map((o, i) => {
            const isSelected = o.value === selected?.value;
            return (
              <li
                key={o.value}
                id={optionId(i)}
                data-index={i}
                role="option"
                aria-selected={isSelected}
                className={`flex min-h-11 cursor-pointer items-center gap-2 px-3 py-2 text-[15px] ${i === active ? 'bg-primary-soft' : ''}`}
                onPointerDown={(e) => e.preventDefault()}
                onClick={() => choose(o)}
                onPointerMove={() => setActive(i)}
              >
                <span className="min-w-0 flex-1">
                  <span className={`block truncate ${isSelected ? 'font-semibold text-primary' : 'text-ink'}`}>{o.label}</span>
                  {o.hint ? <span className="block truncate text-xs text-muted">{o.hint}</span> : null}
                </span>
                {isSelected ? (
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={2.5} strokeLinecap="round" strokeLinejoin="round" className="size-4 shrink-0 text-primary" aria-hidden="true">
                    <path d="M20 6 9 17l-5-5" />
                  </svg>
                ) : null}
              </li>
            );
          })}
          {canCreate ? (
            <li
              id={optionId(filtered.length)}
              data-index={filtered.length}
              role="option"
              aria-selected={false}
              className={`flex min-h-11 cursor-pointer items-center gap-2 border-t border-divider px-3 py-2 text-[15px] font-semibold text-primary ${
                active === filtered.length ? 'bg-primary-soft' : ''
              }`}
              onPointerDown={(e) => e.preventDefault()}
              onClick={create}
              onPointerMove={() => setActive(filtered.length)}
            >
              <Icon name="plus" className="size-4 shrink-0" />
              <span className="truncate">{createLabel(text.trim())}</span>
            </li>
          ) : null}
          {rowCount === 0 ? <li className="px-3 py-3 text-sm text-muted">{emptyText}</li> : null}
        </ul>
      ) : null}

      {error ? (
        <FieldError id={errorId}>{error}</FieldError>
      ) : created ? (
        <p className="mt-1.5 text-xs text-muted">Yeni kayıt olarak eklenecek.</p>
      ) : hint ? (
        <p className="mt-1.5 text-xs text-muted">{hint}</p>
      ) : null}
    </div>
  );
}
