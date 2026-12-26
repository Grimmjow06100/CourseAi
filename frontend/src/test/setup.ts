import '@testing-library/jest-dom/vitest'

// jsdom has no layout engine. The Radix checkbox and radio inputs only need the observer to exist.
vi.stubGlobal(
  'ResizeObserver',
  vi.fn(function ResizeObserver() {
    return { observe: vi.fn(), unobserve: vi.fn(), disconnect: vi.fn() }
  }),
)
