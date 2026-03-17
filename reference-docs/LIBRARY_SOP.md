# Motadata React Library — Standard Operating Procedure (SOP)

> **Purpose:** This document is the single source of truth for AI agents generating code that imports from `motadata-react-library`. Read this BEFORE generating any import statements or component usage.

---

## 1. Installation & Setup

```bash
npm install motadata-react-library
```

### Required CSS Import (MANDATORY)

Every app using this library MUST import the stylesheet once at the root:

```tsx
import 'motadata-react-library/styles.css';
```

Without this import, no component will render correctly.

### Package Entry Points

| Format   | Path                |
| -------- | ------------------- |
| ESM      | `dist/index.js`     |
| CJS      | `dist/index.cjs`    |
| Types    | `dist/index.d.ts`   |
| CSS      | `dist/styles.css`   |

---

## 2. Import Rules

All imports come from the package root. There are NO deep imports.

```tsx
// ✅ CORRECT — always import from package root
import { Button, Dialog, DialogContent } from 'motadata-react-library';
import type { ButtonProps, DialogContentProps } from 'motadata-react-library';

// ❌ WRONG — no deep imports exist
import { Button } from 'motadata-react-library/Button';
import { Dialog } from 'motadata-react-library/components/Dialog';
```

### Type-Only Imports

Always use `import type` for types:

```tsx
import type { ButtonProps, SelectOption } from 'motadata-react-library';
```

---

## 3. CSS Class Prefix

All Tailwind CSS classes in this library use the `mdt-` prefix. When customizing or extending components:

```tsx
// ✅ CORRECT
className="mdt-flex mdt-items-center mdt-gap-2"

// ❌ WRONG — unprefixed classes will not work
className="flex items-center gap-2"
```

### Semantic Colors Only

Never use hardcoded color values. Use semantic tokens:

```
primary, primary-foreground
secondary, secondary-foreground
accent, accent-foreground
destructive, destructive-foreground
muted, muted-foreground
success, success-foreground
warning, warning-foreground
info, info-foreground
background, foreground, border, input, ring
```

Example:

```tsx
// ✅ CORRECT
className="mdt-bg-primary mdt-text-primary-foreground"

// ❌ WRONG
className="mdt-bg-blue-500 mdt-text-white"
```

---

## 4. Complete Export Registry

### CRITICAL: What Does NOT Exist

These are common hallucinations. **None of these exports exist:**

| Hallucinated Name | Correct Name | Notes |
| --- | --- | --- |
| `Switch` | `MotadataSwitch` | Renamed to avoid conflicts |
| `Toaster` | `Toast` | Component name is `Toast`, trigger function is `toast()` |
| `FormItem` | Does not exist | Use `FormField` + `FormControl` instead |
| `Label` | `FormLabel` | Only available as part of Form compound component |
| `AlertDialog` | Does not exist | Use `Dialog` with destructive styling |
| `Badge` | Does not exist | Use `TagPill` instead |
| `Avatar` | Does not exist | Not in this library |
| `Card` | Does not exist | Build with `Container` or plain div |
| `Accordion` | Does not exist | Not in this library |
| `NavigationMenu` | Does not exist | Use `Sidebar` or `Toolbar` |
| `Progress` | Does not exist | Not in this library |
| `Slider` | Does not exist | Not in this library |
| `Calendar` | Does not exist | Not in this library |
| `DatePicker` | Does not exist | Not in this library |
| `Breadcrumb` | Does not exist | Not in this library |
| `Carousel` | Does not exist | Not in this library |
| `Collapsible` | Does not exist | Use `SidebarCollapse` inside Sidebar |
| `AspectRatio` | Does not exist | Not in this library |
| `Menubar` | Does not exist | Use `Toolbar` + `DropdownMenu` |
| `ContextMenu` | Does not exist | Use `DropdownMenu` |

---

### 4.1 Button

```tsx
import { Button, ButtonVariants } from 'motadata-react-library';
import type { ButtonProps, ButtonVariantsType } from 'motadata-react-library';
```

**Variants:**

| Prop | Values | Default |
| --- | --- | --- |
| `variant` | `'primary'` \| `'secondary'` \| `'outline'` \| `'ghost'` \| `'destructive'` \| `'link'` | `'primary'` |
| `size` | `'xs'` \| `'sm'` \| `'md'` \| `'lg'` \| `'xl'` \| `'icon'` | `'md'` |
| `shape` | `'square'` \| `'rounded'` \| `'pill'` \| `'circle'` | `'rounded'` |
| `elevation` | `0` \| `1` \| `2` \| `3` | `0` |
| `fullWidth` | `boolean` | `false` |
| `active` | `boolean` | `false` |

**Extended Props:**

| Prop | Type | Description |
| --- | --- | --- |
| `loading` | `boolean` | Shows spinner, disables button |
| `loadingText` | `string \| ReactNode` | Text while loading |
| `loadingPosition` | `'left' \| 'right' \| 'center'` | Spinner position |
| `success` | `boolean` | Shows checkmark icon |
| `successText` | `string \| ReactNode` | Text when success |
| `error` | `boolean` | Error styling |
| `color` | `'primary' \| 'secondary' \| 'success' \| 'warning' \| 'error' \| 'info'` | Color override |
| `leftIcon` | `ReactNode` | Icon before text |
| `rightIcon` | `ReactNode` | Icon after text |
| `iconSize` | `'xs' \| 'sm' \| 'md' \| 'lg'` | Icon size |
| `iconSpacing` | `'compact' \| 'normal' \| 'relaxed'` | Space between icon and text |
| `badge` | `string \| number \| ReactNode` | Badge indicator |
| `badgePosition` | `'top-right' \| 'top-left' \| 'bottom-right'` | Badge placement |
| `ripple` | `boolean` | Material-style ripple effect |
| `uppercase` | `boolean` | Uppercase text |
| `href` | `string` | Renders as anchor tag |
| `target` | `'_blank' \| '_self' \| '_parent' \| '_top'` | Link target |
| `asChild` | `boolean` | Radix Slot pattern |
| `tooltipContent` | `string \| ReactNode` | Built-in tooltip |
| `ariaLabel` | `string` | Accessible label |

**Usage:**

```tsx
<Button variant="primary" size="md">Click me</Button>
<Button variant="destructive" loading loadingText="Deleting...">Delete</Button>
<Button variant="outline" leftIcon={<Icon name="plus" />}>Add Item</Button>
<Button href="/dashboard" variant="link">Go to Dashboard</Button>
```

---

### 4.2 ButtonGroup

```tsx
import { ButtonGroup } from 'motadata-react-library';
import type { ButtonGroupProps } from 'motadata-react-library';
```

**Variants:**

| Prop | Values | Default |
| --- | --- | --- |
| `orientation` | `'horizontal'` \| `'vertical'` | `'horizontal'` |
| `variant` | `'default'` \| `'attached'` | `'attached'` |
| `size` | `'xs'` \| `'sm'` \| `'md'` \| `'lg'` \| `'xl'` | — |
| `fullWidth` | `boolean` | `false` |

**Usage:**

```tsx
<ButtonGroup orientation="horizontal">
  <Button variant="outline">Left</Button>
  <Button variant="outline">Center</Button>
  <Button variant="outline">Right</Button>
</ButtonGroup>
```

---

### 4.3 Input

```tsx
import { Input, InputVariants } from 'motadata-react-library';
import type { InputProps, InputVariantsType } from 'motadata-react-library';
```

**Variants:**

| Prop | Values | Default |
| --- | --- | --- |
| `size` | `'sm'` \| `'md'` \| `'lg'` | `'md'` |
| `hasError` | `boolean` | `false` |

**Props:**

| Prop | Type | Description |
| --- | --- | --- |
| `label` | `string` | Label text above input |
| `error` | `string` | Error message below input |
| `helperText` | `string` | Helper text below input |
| `startAdornment` | `ReactNode` | Element at start of input |
| `endAdornment` | `ReactNode` | Element at end of input |
| `wrapperClassName` | `string` | Class for outer container |

**Usage:**

```tsx
<Input label="Email" type="email" placeholder="you@example.com" />
<Input label="Password" type="password" error="Password is required" hasError />
<Input startAdornment={<Icon name="search" />} placeholder="Search..." />
```

---

### 4.4 InputGroup (Compound Component)

```tsx
import {
  InputGroup,
  InputGroupAddon,
  InputGroupInput,
  InputGroupText,
  InputGroupButton,
  InputGroupTextarea,
} from 'motadata-react-library';
```

**InputGroupAddon `align` values:** `'inline-start'` | `'inline-end'` | `'block-start'` | `'block-end'`

**InputGroupText/Button `align` values:** `'inline-start'` | `'inline-end'`

**Usage:**

```tsx
<InputGroup>
  <InputGroupText align="inline-start">https://</InputGroupText>
  <InputGroupInput placeholder="example.com" />
  <InputGroupButton align="inline-end">Go</InputGroupButton>
</InputGroup>
```

---

### 4.5 Textarea

```tsx
import { Textarea, textareaVariants } from 'motadata-react-library';
import type { TextareaProps } from 'motadata-react-library';
```

**Variants:**

| Prop | Values | Default |
| --- | --- | --- |
| `size` | `'sm'` \| `'md'` \| `'lg'` | `'md'` |
| `variant` | `'default'` \| `'filled'` | `'default'` |
| `hasError` | `boolean` | `false` |
| `resize` | `'none'` \| `'vertical'` \| `'both'` | `'vertical'` |

**Props:** Same pattern as Input — `label`, `error`, `helperText`, `wrapperClassName`.

---

### 4.6 Select

```tsx
import { Select, selectTriggerVariants } from 'motadata-react-library';
import type { SelectProps, SelectOption, SelectOptionGroup, SelectMode, SelectSize } from 'motadata-react-library';
```

**Props:**

| Prop | Type | Default | Description |
| --- | --- | --- | --- |
| `options` | `SelectOption[]` | **required** | Array of options |
| `mode` | `'single'` \| `'multiple'` | `'single'` | Selection mode |
| `value` | `string \| string[] \| null` | — | Controlled value |
| `defaultValue` | `string \| string[]` | — | Uncontrolled default |
| `onChange` | `(value) => void` | — | Change handler |
| `placeholder` | `string` | — | Placeholder text |
| `size` | `'sm'` \| `'md'` \| `'lg'` | `'md'` | Trigger size |
| `variant` | `'default'` \| `'borderless'` | `'default'` | Visual style |
| `placement` | `'bottom'` \| `'overlay'` | `'bottom'` | Dropdown position |
| `disabled` | `boolean` | `false` | Disabled state |
| `searchable` | `boolean` | `false` | Enable search filter |
| `searchPlaceholder` | `string` | — | Search input placeholder |
| `virtual` | `boolean` | `false` | Virtual scrolling for large lists |
| `showPills` | `boolean` | `false` | Show pills for multi-select |
| `clearable` | `boolean` | `false` | Show clear button |
| `selectAll` | `boolean` | `false` | Show select-all checkbox (multi) |
| `renderTrigger` | `function` | — | Custom trigger renderer |
| `renderItem` | `function` | — | Custom item renderer |
| `renderValue` | `function` | — | Custom value renderer |

**SelectOption type:**

```tsx
interface SelectOption {
  value: string | number;
  label: string;
  description?: string;
  disabled?: boolean;
  icon?: ReactNode;
  avatar?: string;
  group?: string;
  metadata?: Record<string, unknown>;
}
```

**Usage:**

```tsx
const options: SelectOption[] = [
  { value: 'react', label: 'React' },
  { value: 'vue', label: 'Vue' },
  { value: 'angular', label: 'Angular', disabled: true },
];

<Select options={options} placeholder="Select framework" />
<Select options={options} mode="multiple" searchable showPills clearable selectAll />
```

---

### 4.7 Combobox

```tsx
import { Combobox, comboboxTriggerVariants } from 'motadata-react-library';
import type { ComboboxProps, ComboboxOption, RenderOptionProps, RenderTriggerProps } from 'motadata-react-library';
```

**ComboboxOption type:**

```tsx
interface ComboboxOption {
  value: string | number;
  label: string;
  [key: string]: unknown;
}
```

Combobox is a searchable/filterable select with support for custom rendering of both trigger and options.

---

### 4.8 Dialog (Compound Component)

```tsx
import {
  Dialog,
  DialogPortal,
  DialogOverlay,
  DialogTrigger,
  DialogClose,
  DialogContent,
  DialogHeader,
  DialogFooter,
  DialogTitle,
  DialogDescription,
} from 'motadata-react-library';
```

**DialogContent Props:**

| Prop | Type | Default |
| --- | --- | --- |
| `showCloseButton` | `boolean` | `true` |

**Usage:**

```tsx
<Dialog>
  <DialogTrigger asChild>
    <Button>Open Dialog</Button>
  </DialogTrigger>
  <DialogContent>
    <DialogHeader>
      <DialogTitle>Confirm Action</DialogTitle>
      <DialogDescription>Are you sure you want to proceed?</DialogDescription>
    </DialogHeader>
    <div>Dialog body content here</div>
    <DialogFooter>
      <DialogClose asChild>
        <Button variant="outline">Cancel</Button>
      </DialogClose>
      <Button variant="primary">Confirm</Button>
    </DialogFooter>
  </DialogContent>
</Dialog>
```

---

### 4.9 Sheet (Slide-out Panel)

```tsx
import {
  Sheet,
  SheetPortal,
  SheetOverlay,
  SheetTrigger,
  SheetClose,
  SheetContent,
  SheetHeader,
  SheetFooter,
  SheetTitle,
  SheetDescription,
  sheetVariants,
} from 'motadata-react-library';
```

**SheetContent Props:**

| Prop | Type | Default |
| --- | --- | --- |
| `side` | `'top'` \| `'right'` \| `'bottom'` \| `'left'` | `'right'` |
| `showCloseButton` | `boolean` | `true` |

**Usage:**

```tsx
<Sheet>
  <SheetTrigger asChild>
    <Button>Open Panel</Button>
  </SheetTrigger>
  <SheetContent side="right">
    <SheetHeader>
      <SheetTitle>Settings</SheetTitle>
      <SheetDescription>Manage your preferences</SheetDescription>
    </SheetHeader>
    <div>Panel content</div>
    <SheetFooter>
      <Button>Save</Button>
    </SheetFooter>
  </SheetContent>
</Sheet>
```

---

### 4.10 DropdownMenu (Compound Component)

```tsx
import {
  DropdownMenu,
  DropdownMenuTrigger,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuCheckboxItem,
  DropdownMenuRadioItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuShortcut,
  DropdownMenuGroup,
  DropdownMenuPortal,
  DropdownMenuSub,
  DropdownMenuSubContent,
  DropdownMenuSubTrigger,
  DropdownMenuRadioGroup,
} from 'motadata-react-library';
```

> **Note:** `Dropdown` is a deprecated alias for `DropdownMenu`. Always use `DropdownMenu`.

**Usage:**

```tsx
<DropdownMenu>
  <DropdownMenuTrigger asChild>
    <Button variant="outline">Options</Button>
  </DropdownMenuTrigger>
  <DropdownMenuContent>
    <DropdownMenuLabel>Actions</DropdownMenuLabel>
    <DropdownMenuSeparator />
    <DropdownMenuItem>Edit</DropdownMenuItem>
    <DropdownMenuItem>Duplicate</DropdownMenuItem>
    <DropdownMenuSeparator />
    <DropdownMenuItem>Delete</DropdownMenuItem>
  </DropdownMenuContent>
</DropdownMenu>
```

---

### 4.11 Popover (Compound Component)

```tsx
import { Popover, PopoverTrigger, PopoverContent, PopoverAnchor, PopoverClose } from 'motadata-react-library';
import type { PopoverProps, PopoverTriggerProps, PopoverContentProps } from 'motadata-react-library';
```

**Usage:**

```tsx
<Popover>
  <PopoverTrigger asChild>
    <Button variant="outline">Info</Button>
  </PopoverTrigger>
  <PopoverContent>
    <p>Popover content here</p>
  </PopoverContent>
</Popover>
```

---

### 4.12 HoverCard (Compound Component)

```tsx
import { HoverCard, HoverCardTrigger, HoverCardContent, HoverCardPortal, HoverCardArrow } from 'motadata-react-library';
```

**Usage:**

```tsx
<HoverCard>
  <HoverCardTrigger asChild>
    <a href="/profile">@username</a>
  </HoverCardTrigger>
  <HoverCardContent>
    <p>User profile preview</p>
  </HoverCardContent>
</HoverCard>
```

---

### 4.13 Tooltip (Compound Component)

```tsx
import { Tooltip, TooltipTrigger, TooltipContent, TooltipProvider } from 'motadata-react-library';
```

> **IMPORTANT:** Wrap your app (or a section) with `<TooltipProvider>` for tooltips to work.

**Usage:**

```tsx
<TooltipProvider>
  <Tooltip>
    <TooltipTrigger asChild>
      <Button variant="icon"><Icon name="info" /></Button>
    </TooltipTrigger>
    <TooltipContent>
      <p>Helpful information</p>
    </TooltipContent>
  </Tooltip>
</TooltipProvider>
```

---

### 4.14 Toast

```tsx
import { Toast, toast } from 'motadata-react-library';
import type { ToastProps, ToasterProps, ToastPosition, ToastTheme } from 'motadata-react-library';
```

> **IMPORTANT:** There is NO `Toaster` export. The component is called `Toast`.

**Step 1 — Add `<Toast />` to your app root (once):**

```tsx
function App() {
  return (
    <>
      <RouterOutlet />
      <Toast position="top-right" richColors closeButton />
    </>
  );
}
```

**Step 2 — Trigger toasts anywhere with `toast()`:**

```tsx
toast('Default message');
toast.success('Item saved successfully');
toast.error('Failed to delete item');
toast.warning('This action cannot be undone');
toast.info('New version available');
toast.promise(saveData(), {
  loading: 'Saving...',
  success: 'Saved!',
  error: 'Failed to save',
});
```

**Toast component props:**

| Prop | Type | Default |
| --- | --- | --- |
| `position` | `'top-left'` \| `'top-center'` \| `'top-right'` \| `'bottom-left'` \| `'bottom-center'` \| `'bottom-right'` | `'bottom-right'` |
| `theme` | `'light'` \| `'dark'` \| `'system'` | `'system'` |
| `richColors` | `boolean` | `false` |
| `expand` | `boolean` | `false` |
| `duration` | `number` | — |
| `visibleToasts` | `number` | — |
| `closeButton` | `boolean` | `false` |

---

### 4.15 Tabs (Compound Component)

```tsx
import { Tabs, TabsList, TabsTrigger, TabsContent } from 'motadata-react-library';
import type { TabsProps, TabsListProps, TabsTriggerProps, TabsContentProps, TabsVariant } from 'motadata-react-library';
```

**TabsList Variants:**

| Prop | Values | Default |
| --- | --- | --- |
| `variant` | `'default'` \| `'underline'` \| `'card'` \| `'pills'` | `'default'` |
| `fullWidth` | `boolean` | `false` |

**Usage:**

```tsx
<Tabs defaultValue="tab1">
  <TabsList variant="underline">
    <TabsTrigger value="tab1">General</TabsTrigger>
    <TabsTrigger value="tab2">Security</TabsTrigger>
    <TabsTrigger value="tab3">Notifications</TabsTrigger>
  </TabsList>
  <TabsContent value="tab1">General settings...</TabsContent>
  <TabsContent value="tab2">Security settings...</TabsContent>
  <TabsContent value="tab3">Notification preferences...</TabsContent>
</Tabs>
```

---

### 4.16 Form (Compound Component)

```tsx
import { Form, FormField, FormLabel, FormControl, FormMessage, FormDescription } from 'motadata-react-library';
import type { FormProps, FormFieldProps, FormLabelProps, FormControlProps, FormMessageProps, FormDescriptionProps } from 'motadata-react-library';
```

> **IMPORTANT:** There is NO `FormItem` export. Use `FormField` as the field wrapper.

**Usage:**

```tsx
<Form onSubmit={handleSubmit}>
  <FormField>
    <FormLabel>Email</FormLabel>
    <FormControl>
      <Input type="email" placeholder="you@example.com" />
    </FormControl>
    <FormDescription>We will never share your email.</FormDescription>
    <FormMessage>Email is required</FormMessage>
  </FormField>
</Form>
```

---

### 4.17 Checkbox

```tsx
import { Checkbox, checkboxVariants } from 'motadata-react-library';
import type { CheckboxProps, CheckboxVariants } from 'motadata-react-library';
```

**Variants:**

| Prop | Values | Default |
| --- | --- | --- |
| `variant` | `'default'` \| `'card'` \| `'card-with-checkbox'` | `'default'` |

**Usage:**

```tsx
<Checkbox id="terms" />
<label htmlFor="terms">Accept terms</label>

<Checkbox variant="card" label="Option A" description="Description for option A" />
```

---

### 4.18 Radio (Compound Component)

```tsx
import { RadioGroup, RadioGroupItem, radioGroupItemVariants } from 'motadata-react-library';
import type { RadioGroupProps, RadioGroupItemProps, RadioGroupItemVariants } from 'motadata-react-library';
```

**Variants:**

| Prop | Values | Default |
| --- | --- | --- |
| `variant` | `'default'` \| `'card'` \| `'card-with-checkbox'` | `'default'` |

**Usage:**

```tsx
<RadioGroup defaultValue="option1" onValueChange={setValue}>
  <RadioGroupItem value="option1" id="opt1" />
  <label htmlFor="opt1">Option 1</label>
  <RadioGroupItem value="option2" id="opt2" />
  <label htmlFor="opt2">Option 2</label>
</RadioGroup>
```

---

### 4.19 MotadataSwitch

```tsx
import { MotadataSwitch, motadataSwitchRootVariants, motadataSwitchThumbVariants } from 'motadata-react-library';
import type { MotadataSwitchProps, MotadataSwitchVariants } from 'motadata-react-library';
```

> **CRITICAL:** The export name is `MotadataSwitch`, NOT `Switch`.

**Variants:**

| Prop | Values | Default |
| --- | --- | --- |
| `size` | `'sm'` \| `'md'` \| `'lg'` | `'md'` |

**Usage:**

```tsx
<MotadataSwitch id="notifications" />
<label htmlFor="notifications">Enable notifications</label>
```

---

### 4.20 Toggle

```tsx
import { Toggle, toggleVariants } from 'motadata-react-library';
import type { ToggleProps, ToggleVariants } from 'motadata-react-library';
```

**Variants:**

| Prop | Values | Default |
| --- | --- | --- |
| `variant` | `'default'` \| `'outline'` | `'default'` |
| `size` | `'sm'` \| `'md'` \| `'lg'` | `'md'` |

---

### 4.21 ToggleGroup (Compound Component)

```tsx
import { ToggleGroup, ToggleGroupItem, toggleGroupVariants, toggleGroupItemVariants } from 'motadata-react-library';
import type {
  ToggleGroupProps,
  ToggleGroupSingleProps,
  ToggleGroupMultipleProps,
  ToggleGroupItemProps,
} from 'motadata-react-library';
```

Supports `type="single"` or `type="multiple"` selection modes.

**Usage:**

```tsx
<ToggleGroup type="single" defaultValue="center">
  <ToggleGroupItem value="left">Left</ToggleGroupItem>
  <ToggleGroupItem value="center">Center</ToggleGroupItem>
  <ToggleGroupItem value="right">Right</ToggleGroupItem>
</ToggleGroup>
```

---

### 4.22 Table (Compound Component)

```tsx
import { Table, TableHeader, TableBody, TableFooter, TableRow, TableHead, TableCell, TableCaption } from 'motadata-react-library';
```

**Usage:**

```tsx
<Table>
  <TableCaption>User List</TableCaption>
  <TableHeader>
    <TableRow>
      <TableHead>Name</TableHead>
      <TableHead>Email</TableHead>
      <TableHead>Role</TableHead>
    </TableRow>
  </TableHeader>
  <TableBody>
    <TableRow>
      <TableCell>John Doe</TableCell>
      <TableCell>john@example.com</TableCell>
      <TableCell>Admin</TableCell>
    </TableRow>
  </TableBody>
</Table>
```

---

### 4.23 Pagination (Compound Component)

```tsx
import {
  Pagination,
  PaginationContent,
  PaginationItem,
  PaginationLink,
  PaginationPrevious,
  PaginationNext,
  PaginationEllipsis,
  paginationLinkVariants,
} from 'motadata-react-library';
```

**PaginationLink Variants:**

| Prop | Values | Default |
| --- | --- | --- |
| `variant` | `'default'` \| `'outline'` \| `'active'` | `'default'` |
| `size` | `'sm'` \| `'md'` \| `'lg'` | `'md'` |

**Usage:**

```tsx
<Pagination>
  <PaginationContent>
    <PaginationItem><PaginationPrevious href="#" /></PaginationItem>
    <PaginationItem><PaginationLink href="#">1</PaginationLink></PaginationItem>
    <PaginationItem><PaginationLink href="#" isActive>2</PaginationLink></PaginationItem>
    <PaginationItem><PaginationLink href="#">3</PaginationLink></PaginationItem>
    <PaginationItem><PaginationEllipsis /></PaginationItem>
    <PaginationItem><PaginationNext href="#" /></PaginationItem>
  </PaginationContent>
</Pagination>
```

---

### 4.24 Icon

```tsx
import { Icon, iconVariants, iconRegistry, iconNames } from 'motadata-react-library';
import type { IconProps, IconVariants, IconName, IconSize, IconColor } from 'motadata-react-library';
```

**Icon accepts EITHER `name` OR `src` (never both):**

| Prop | Type | Description |
| --- | --- | --- |
| `name` | `IconName` | Registered icon name from `iconNames` |
| `src` | `string` | External SVG URL |
| `size` | `'xs'` \| `'sm'` \| `'md'` \| `'lg'` \| `'xl'` \| `number` | Icon size |
| `color` | `'current'` \| `'primary'` \| `'secondary'` \| `'success'` \| `'destructive'` \| `'warning'` \| `'info'` \| `'muted'` \| `'foreground'` | Icon color |
| `strokeWidth` | `number` | SVG stroke width |
| `aria-label` | `string` | Required if icon conveys meaning |
| `aria-hidden` | `boolean` | Set `true` for decorative icons |

**Usage:**

```tsx
<Icon name="search" size="md" color="primary" />
<Icon name="close" size="sm" aria-label="Close" />
<Icon src="https://example.com/icon.svg" size={24} />
```

---

### 4.25 Spinner

```tsx
import { Spinner, spinnerVariants } from 'motadata-react-library';
import type { SpinnerProps, SpinnerVariants } from 'motadata-react-library';
```

**Variants:**

| Prop | Values | Default |
| --- | --- | --- |
| `variant` | `'default'` \| `'primary'` \| `'secondary'` \| `'success'` \| `'destructive'` | `'default'` |
| `size` | `'sm'` \| `'md'` \| `'lg'` \| `'xl'` | `'md'` |

---

### 4.26 Skeleton

```tsx
import { Skeleton, skeletonVariants } from 'motadata-react-library';
import type { SkeletonProps, SkeletonVariants } from 'motadata-react-library';
```

**Variants:**

| Prop | Values | Default |
| --- | --- | --- |
| `variant` | `'default'` \| `'lighter'` \| `'darker'` | `'default'` |

**Usage:**

```tsx
<Skeleton className="mdt-h-12 mdt-w-12 mdt-rounded-full" />
<Skeleton className="mdt-h-4 mdt-w-[250px]" />
```

---

### 4.27 TagPill

```tsx
import { TagPill, tagPillVariants } from 'motadata-react-library';
import type { TagPillProps, TagPillVariants } from 'motadata-react-library';
```

> **NOTE:** There is no `Badge` component. Use `TagPill` instead.

**Variants:**

| Prop | Values | Default |
| --- | --- | --- |
| `variant` | `'default'` \| `'yellow'` \| `'blue'` \| `'green'` \| `'red'` \| `'purple'` \| `'orange'` \| `'pink'` \| `'teal'` \| `'cyan'` | `'default'` |
| `size` | `'sm'` \| `'md'` \| `'lg'` | `'md'` |

**Props:**

| Prop | Type | Description |
| --- | --- | --- |
| `icon` | `ReactNode` | Icon before text |
| `onClose` | `() => void` | If provided, shows close button |

**Usage:**

```tsx
<TagPill variant="green">Active</TagPill>
<TagPill variant="red" onClose={() => remove(id)}>Error</TagPill>
<TagPill variant="blue" icon={<Icon name="tag" size="xs" />}>Label</TagPill>
```

---

### 4.28 Item

```tsx
import { Item, itemVariants } from 'motadata-react-library';
import type { ItemProps, ItemVariants } from 'motadata-react-library';
```

**Variants:**

| Prop | Values | Default |
| --- | --- | --- |
| `variant` | `'default'` \| `'ghost'` \| `'active'` \| `'destructive'` | `'default'` |
| `size` | `'sm'` \| `'md'` \| `'lg'` | `'md'` |
| `clickable` | `boolean` | `false` |

**Props:**

| Prop | Type | Description |
| --- | --- | --- |
| `icon` | `ReactNode` | Leading icon |
| `label` | `string` | Primary text |
| `description` | `string` | Secondary text |
| `disabled` | `boolean` | Disabled state |
| `active` | `boolean` | Active state |
| `onClick` | `() => void` | Click handler |

---

### 4.29 OTPInput

```tsx
import { OTPInput } from 'motadata-react-library';
import type { OTPInputProps } from 'motadata-react-library';
```

Specialized input for one-time password / verification code entry.

---

### 4.30 Command (Compound Component)

```tsx
import {
  Command,
  CommandDialog,
  CommandInput,
  CommandList,
  CommandEmpty,
  CommandGroup,
  CommandItem,
  CommandSeparator,
  CommandShortcut,
} from 'motadata-react-library';
```

Based on the `cmdk` library. Use for command palettes and searchable command menus.

**Usage:**

```tsx
<Command>
  <CommandInput placeholder="Type a command..." />
  <CommandList>
    <CommandEmpty>No results found.</CommandEmpty>
    <CommandGroup heading="Actions">
      <CommandItem>New File</CommandItem>
      <CommandItem>New Folder</CommandItem>
    </CommandGroup>
    <CommandSeparator />
    <CommandGroup heading="Settings">
      <CommandItem>Profile<CommandShortcut>⌘P</CommandShortcut></CommandItem>
      <CommandItem>Settings<CommandShortcut>⌘,</CommandShortcut></CommandItem>
    </CommandGroup>
  </CommandList>
</Command>
```

---

## 5. Layout Components

### 5.1 Container

```tsx
import { Container, containerVariants } from 'motadata-react-library';
import type { ContainerProps } from 'motadata-react-library';
```

**Variants:**

| Prop | Values | Default |
| --- | --- | --- |
| `maxWidth` | `'sm'` \| `'md'` \| `'lg'` \| `'xl'` \| `'2xl'` \| `'full'` | — |
| `padding` | `'none'` \| `'sm'` \| `'md'` \| `'lg'` \| `'xl'` | — |
| `paddingY` | `'none'` \| `'sm'` \| `'md'` \| `'lg'` \| `'xl'` | — |
| `centered` | `boolean` | `true` |

**Polymorphic:** Supports `as` prop to change rendered element.

```tsx
<Container maxWidth="lg" padding="md">
  <h1>Page content</h1>
</Container>
<Container as="section" maxWidth="xl">...</Container>
```

---

### 5.2 Stack

```tsx
import { Stack, stackVariants } from 'motadata-react-library';
import type { StackProps } from 'motadata-react-library';
```

**Variants:**

| Prop | Values | Default |
| --- | --- | --- |
| `direction` | `'vertical'` \| `'horizontal'` | `'vertical'` |
| `gap` | `'none'` \| `'xs'` \| `'sm'` \| `'md'` \| `'lg'` \| `'xl'` \| `'2xl'` \| `'3xl'` | `'md'` |
| `justify` | `'start'` \| `'center'` \| `'end'` \| `'between'` \| `'around'` \| `'evenly'` | — |
| `align` | `'start'` \| `'center'` \| `'end'` \| `'stretch'` \| `'baseline'` | — |
| `wrap` | `boolean` | `false` |
| `fullWidth` | `boolean` | `false` |
| `divider` | `boolean` | `false` |

```tsx
<Stack direction="vertical" gap="lg">
  <Input label="Name" />
  <Input label="Email" />
  <Button>Submit</Button>
</Stack>
```

---

### 5.3 Flex

```tsx
import { Flex, flexVariants } from 'motadata-react-library';
import type { FlexProps } from 'motadata-react-library';
```

**Variants:**

| Prop | Values | Default |
| --- | --- | --- |
| `direction` | `'row'` \| `'row-reverse'` \| `'col'` \| `'col-reverse'` | `'row'` |
| `wrap` | `'wrap'` \| `'nowrap'` \| `'wrap-reverse'` | `'nowrap'` |
| `justify` | `'start'` \| `'end'` \| `'center'` \| `'between'` \| `'around'` \| `'evenly'` | — |
| `align` | `'start'` \| `'end'` \| `'center'` \| `'baseline'` \| `'stretch'` | — |
| `gap` / `gapX` / `gapY` | Spacing values | — |

---

### 5.4 Grid

```tsx
import { Grid, gridVariants } from 'motadata-react-library';
import type { GridProps } from 'motadata-react-library';
```

**Variants:**

| Prop | Values | Default |
| --- | --- | --- |
| `columns` | `1`–`12` \| `'auto'` | — |
| `rows` | `1`–`6` \| `'auto'` | — |
| `gap` / `gapX` / `gapY` | Spacing values | — |
| `autoFlow` | `'row'` \| `'col'` \| `'dense'` \| `'rowDense'` \| `'colDense'` | — |

```tsx
<Grid columns={3} gap="md">
  <div>Col 1</div>
  <div>Col 2</div>
  <div>Col 3</div>
</Grid>
```

---

### 5.5 Separator

```tsx
import { Separator, separatorVariants } from 'motadata-react-library';
import type { SeparatorProps } from 'motadata-react-library';
```

**Variants:**

| Prop | Values | Default |
| --- | --- | --- |
| `orientation` | `'horizontal'` \| `'vertical'` | `'horizontal'` |
| `variant` | `'solid'` \| `'dashed'` \| `'dotted'` | `'solid'` |
| `thickness` | `'thin'` \| `'medium'` \| `'thick'` | `'thin'` |
| `spacing` | `'none'` \| `'sm'` \| `'md'` \| `'lg'` \| `'xl'` | `'md'` |

**Props:**

| Prop | Type | Default |
| --- | --- | --- |
| `decorative` | `boolean` | `true` |
| `label` | `string` | — |
| `labelPosition` | `'left'` \| `'center'` \| `'right'` | `'center'` |

---

## 6. Navigation & Layout Components

### 6.1 Sidebar (Compound Component)

```tsx
import {
  Sidebar,
  SidebarHeader,
  SidebarSearch,
  SidebarContent,
  SidebarSection,
  SidebarLabel,
  SidebarCollapse,
  SidebarItem,
  SidebarFooter,
  sidebarVariants,
} from 'motadata-react-library';
```

**Usage:**

```tsx
<Sidebar>
  <SidebarHeader>
    <h2>App Name</h2>
  </SidebarHeader>
  <SidebarSearch placeholder="Search..." />
  <SidebarContent>
    <SidebarSection>
      <SidebarLabel>Main Menu</SidebarLabel>
      <SidebarItem icon={<Icon name="home" />} active>Dashboard</SidebarItem>
      <SidebarItem icon={<Icon name="users" />}>Users</SidebarItem>
      <SidebarCollapse label="Settings" icon={<Icon name="settings" />}>
        <SidebarItem>General</SidebarItem>
        <SidebarItem>Security</SidebarItem>
      </SidebarCollapse>
    </SidebarSection>
  </SidebarContent>
  <SidebarFooter>
    <SidebarItem>Logout</SidebarItem>
  </SidebarFooter>
</Sidebar>
```

---

### 6.2 Toolbar (Compound Component)

```tsx
import { Toolbar, ToolbarSection, ToolbarSpacer, toolbarVariants } from 'motadata-react-library';
import type { ToolbarProps } from 'motadata-react-library';
```

**Usage:**

```tsx
<Toolbar>
  <ToolbarSection>
    <Button variant="ghost" size="sm">File</Button>
    <Button variant="ghost" size="sm">Edit</Button>
  </ToolbarSection>
  <ToolbarSpacer />
  <ToolbarSection>
    <Button variant="primary" size="sm">Save</Button>
  </ToolbarSection>
</Toolbar>
```

---

### 6.3 ScrollArea (Compound Component)

```tsx
import { ScrollArea, ScrollAreaViewport, ScrollBar, ScrollAreaCorner } from 'motadata-react-library';
```

**ScrollBar Props:**

| Prop | Type | Values |
| --- | --- | --- |
| `orientation` | `string` | `'horizontal'` \| `'vertical'` |

**Usage:**

```tsx
<ScrollArea className="mdt-h-[300px]">
  <div>Long scrollable content...</div>
  <ScrollBar orientation="vertical" />
</ScrollArea>
```

---

### 6.4 Resizable (Compound Component)

```tsx
import { ResizablePanelGroup, ResizablePanel, ResizableHandle } from 'motadata-react-library';
```

Based on `react-resizable-panels`.

**Usage:**

```tsx
<ResizablePanelGroup direction="horizontal">
  <ResizablePanel defaultSize={25}>
    <div>Sidebar</div>
  </ResizablePanel>
  <ResizableHandle />
  <ResizablePanel defaultSize={75}>
    <div>Main content</div>
  </ResizablePanel>
</ResizablePanelGroup>
```

---

## 7. Utility: cn()

```tsx
import { cn } from 'motadata-react-library';
```

Combines `clsx` (conditional classes) with `tailwind-merge` (deduplication):

```tsx
cn('mdt-px-4 mdt-py-2', isActive && 'mdt-bg-primary', className)
// Handles conflicts: cn('mdt-px-4', 'mdt-px-8') → 'mdt-px-8'
```

---

## 8. Complete Export Checklist

Use this as a quick lookup before writing any import statement.

### Components

| Export Name | Category |
| --- | --- |
| `Button` | Action |
| `ButtonGroup` | Action |
| `Input` | Form |
| `InputGroup`, `InputGroupAddon`, `InputGroupInput`, `InputGroupText`, `InputGroupButton`, `InputGroupTextarea` | Form |
| `Textarea` | Form |
| `Select` | Form |
| `Combobox` | Form |
| `Checkbox` | Form |
| `RadioGroup`, `RadioGroupItem` | Form |
| `MotadataSwitch` | Form |
| `Toggle` | Form |
| `ToggleGroup`, `ToggleGroupItem` | Form |
| `OTPInput` | Form |
| `Form`, `FormField`, `FormLabel`, `FormControl`, `FormMessage`, `FormDescription` | Form |
| `Dialog`, `DialogPortal`, `DialogOverlay`, `DialogTrigger`, `DialogClose`, `DialogContent`, `DialogHeader`, `DialogFooter`, `DialogTitle`, `DialogDescription` | Overlay |
| `Sheet`, `SheetPortal`, `SheetOverlay`, `SheetTrigger`, `SheetClose`, `SheetContent`, `SheetHeader`, `SheetFooter`, `SheetTitle`, `SheetDescription` | Overlay |
| `DropdownMenu`, `DropdownMenuTrigger`, `DropdownMenuContent`, `DropdownMenuItem`, `DropdownMenuCheckboxItem`, `DropdownMenuRadioItem`, `DropdownMenuLabel`, `DropdownMenuSeparator`, `DropdownMenuShortcut`, `DropdownMenuGroup`, `DropdownMenuPortal`, `DropdownMenuSub`, `DropdownMenuSubContent`, `DropdownMenuSubTrigger`, `DropdownMenuRadioGroup` | Overlay |
| `Popover`, `PopoverTrigger`, `PopoverContent`, `PopoverAnchor`, `PopoverClose` | Overlay |
| `HoverCard`, `HoverCardTrigger`, `HoverCardContent`, `HoverCardPortal`, `HoverCardArrow` | Overlay |
| `Tooltip`, `TooltipTrigger`, `TooltipContent`, `TooltipProvider` | Overlay |
| `Toast`, `toast` | Feedback |
| `Spinner` | Feedback |
| `Skeleton` | Feedback |
| `Command`, `CommandDialog`, `CommandInput`, `CommandList`, `CommandEmpty`, `CommandGroup`, `CommandItem`, `CommandSeparator`, `CommandShortcut` | Navigation |
| `Tabs`, `TabsList`, `TabsTrigger`, `TabsContent` | Navigation |
| `Sidebar`, `SidebarHeader`, `SidebarSearch`, `SidebarContent`, `SidebarSection`, `SidebarLabel`, `SidebarCollapse`, `SidebarItem`, `SidebarFooter` | Navigation |
| `Toolbar`, `ToolbarSection`, `ToolbarSpacer` | Navigation |
| `Pagination`, `PaginationContent`, `PaginationItem`, `PaginationLink`, `PaginationPrevious`, `PaginationNext`, `PaginationEllipsis` | Navigation |
| `Table`, `TableHeader`, `TableBody`, `TableFooter`, `TableRow`, `TableHead`, `TableCell`, `TableCaption` | Data Display |
| `Icon` | Data Display |
| `TagPill` | Data Display |
| `Item` | Data Display |
| `Container` | Layout |
| `Stack` | Layout |
| `Flex` | Layout |
| `Grid` | Layout |
| `Separator` | Layout |
| `ScrollArea`, `ScrollAreaViewport`, `ScrollBar`, `ScrollAreaCorner` | Layout |
| `ResizablePanelGroup`, `ResizablePanel`, `ResizableHandle` | Layout |

### Variant Exports

| Export Name |
| --- |
| `ButtonVariants`, `buttonGroupVariants` |
| `InputVariants`, `textareaVariants` |
| `selectTriggerVariants`, `comboboxTriggerVariants` |
| `checkboxVariants`, `radioGroupItemVariants` |
| `motadataSwitchRootVariants`, `motadataSwitchThumbVariants` |
| `toggleVariants`, `toggleGroupVariants`, `toggleGroupItemVariants` |
| `iconVariants`, `spinnerVariants`, `skeletonVariants` |
| `tagPillVariants`, `itemVariants` |
| `containerVariants`, `stackVariants`, `flexVariants`, `gridVariants` |
| `separatorVariants`, `sheetVariants`, `sidebarVariants`, `toolbarVariants` |
| `paginationLinkVariants` |

### Utility Exports

| Export Name | Description |
| --- | --- |
| `cn` | Class name merge utility |
| `iconRegistry` | Map of registered icons |
| `iconNames` | Available icon name strings |

---

## 9. Common Patterns for AI Code Generation

### Pattern: Page Layout

```tsx
import { Container, Stack, Toolbar, ToolbarSection, ToolbarSpacer, Button } from 'motadata-react-library';

function PageLayout({ children }: { children: React.ReactNode }) {
  return (
    <Container maxWidth="xl" padding="md">
      <Stack direction="vertical" gap="lg">
        <Toolbar>
          <ToolbarSection>
            <h1>Page Title</h1>
          </ToolbarSection>
          <ToolbarSpacer />
          <ToolbarSection>
            <Button>Action</Button>
          </ToolbarSection>
        </Toolbar>
        {children}
      </Stack>
    </Container>
  );
}
```

### Pattern: Form with Validation

```tsx
import { Form, FormField, FormLabel, FormControl, FormMessage, Input, Button, Stack } from 'motadata-react-library';

function LoginForm() {
  return (
    <Form onSubmit={handleSubmit}>
      <Stack direction="vertical" gap="md">
        <FormField>
          <FormLabel>Email</FormLabel>
          <FormControl>
            <Input type="email" placeholder="you@example.com" />
          </FormControl>
          <FormMessage>{errors.email}</FormMessage>
        </FormField>
        <FormField>
          <FormLabel>Password</FormLabel>
          <FormControl>
            <Input type="password" />
          </FormControl>
          <FormMessage>{errors.password}</FormMessage>
        </FormField>
        <Button type="submit" fullWidth>Sign In</Button>
      </Stack>
    </Form>
  );
}
```

### Pattern: Data Table with Actions

```tsx
import {
  Table, TableHeader, TableBody, TableRow, TableHead, TableCell,
  DropdownMenu, DropdownMenuTrigger, DropdownMenuContent, DropdownMenuItem,
  Button, TagPill,
} from 'motadata-react-library';

function UserTable({ users }: { users: User[] }) {
  return (
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead>Name</TableHead>
          <TableHead>Status</TableHead>
          <TableHead>Actions</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {users.map((user) => (
          <TableRow key={user.id}>
            <TableCell>{user.name}</TableCell>
            <TableCell>
              <TagPill variant={user.active ? 'green' : 'red'}>
                {user.active ? 'Active' : 'Inactive'}
              </TagPill>
            </TableCell>
            <TableCell>
              <DropdownMenu>
                <DropdownMenuTrigger asChild>
                  <Button variant="ghost" size="icon">⋯</Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent>
                  <DropdownMenuItem>Edit</DropdownMenuItem>
                  <DropdownMenuItem>Delete</DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  );
}
```

### Pattern: Confirmation Dialog

```tsx
import {
  Dialog, DialogTrigger, DialogContent, DialogHeader, DialogFooter,
  DialogTitle, DialogDescription, DialogClose, Button,
} from 'motadata-react-library';

function DeleteConfirm({ onConfirm }: { onConfirm: () => void }) {
  return (
    <Dialog>
      <DialogTrigger asChild>
        <Button variant="destructive">Delete</Button>
      </DialogTrigger>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Delete Item</DialogTitle>
          <DialogDescription>This action cannot be undone.</DialogDescription>
        </DialogHeader>
        <DialogFooter>
          <DialogClose asChild>
            <Button variant="outline">Cancel</Button>
          </DialogClose>
          <Button variant="destructive" onClick={onConfirm}>Delete</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
```

### Pattern: Settings Page with Sidebar

```tsx
import {
  Sidebar, SidebarContent, SidebarSection, SidebarLabel, SidebarItem,
  Container, Stack, MotadataSwitch, Separator, Flex,
} from 'motadata-react-library';

function SettingsPage() {
  return (
    <Flex>
      <Sidebar>
        <SidebarContent>
          <SidebarSection>
            <SidebarLabel>Settings</SidebarLabel>
            <SidebarItem active>General</SidebarItem>
            <SidebarItem>Security</SidebarItem>
            <SidebarItem>Notifications</SidebarItem>
          </SidebarSection>
        </SidebarContent>
      </Sidebar>
      <Container maxWidth="lg" padding="lg">
        <Stack direction="vertical" gap="lg">
          <Flex justify="between" align="center">
            <span>Enable notifications</span>
            <MotadataSwitch />
          </Flex>
          <Separator />
          <Flex justify="between" align="center">
            <span>Dark mode</span>
            <MotadataSwitch />
          </Flex>
        </Stack>
      </Container>
    </Flex>
  );
}
```

---

## 10. Validation Rule for AI Agents

Before generating ANY code that imports from `motadata-react-library`:

1. **Check Section 4** — verify every component name exists in the export registry
2. **Check Section 4 "What Does NOT Exist"** — ensure you are not using a hallucinated export
3. **Use `mdt-` prefix** on all Tailwind classes
4. **Use semantic colors** — never hardcode color values
5. **Import from package root only** — no deep imports
6. **Use `import type`** for type-only imports
7. **Use correct compound component structure** — e.g., `Dialog` requires `DialogContent`, `DialogHeader`, etc.

If a component you need does not exist in this library, inform the user and suggest building it with the available primitives (Container, Flex, Stack, etc.) rather than guessing an export name.
