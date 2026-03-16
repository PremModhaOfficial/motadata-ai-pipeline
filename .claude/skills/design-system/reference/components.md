# Component API Reference

Detailed props and usage for every component in `motadata-react-library`.

## Actions

### Button

```typescript
import { Button } from 'motadata-react-library'

variant: 'primary' | 'secondary' | 'outline' | 'ghost' | 'destructive' | 'link'
size: 'xs' | 'sm' | 'md' | 'lg' | 'xl' | 'icon'
shape: 'square' | 'rounded' | 'pill' | 'circle'
color: 'primary' | 'secondary' | 'success' | 'warning' | 'error' | 'info'
loading: boolean              // Shows spinner, disables button
loadingText: string | ReactNode
leftIcon, rightIcon: ReactNode
fullWidth: boolean
disabled: boolean
href: string                  // Renders as <a> instead of <button>
asChild: boolean              // Radix Slot pattern

<Button variant="primary" size="md" loading={isSubmitting}>
  Sign In
</Button>
<Button variant="outline" leftIcon={<Icon name="plus" />}>
  Add User
</Button>
```

### ButtonGroup

```typescript
import { ButtonGroup } from 'motadata-react-library'

variant: 'default' | 'outline' | 'soft'
size: 'sm' | 'md' | 'lg'
orientation: 'horizontal' | 'vertical'
attached: boolean  // No gap between buttons

<ButtonGroup variant="outline" size="sm" attached>
  <Button>Left</Button>
  <Button>Center</Button>
  <Button>Right</Button>
</ButtonGroup>
```

### Toggle

```typescript
import { Toggle } from 'motadata-react-library'

variant: 'default' | 'outline'
size: 'sm' | 'md' | 'lg'
pressed: boolean
onPressedChange: (pressed: boolean) => void
```

### ToggleGroup

```typescript
import { ToggleGroup, ToggleGroupItem } from 'motadata-react-library'

type: 'single' | 'multiple'
value: string | string[]
onValueChange: (value) => void
orientation: 'horizontal' | 'vertical'
```

## Form Components

### Input

```typescript
import { Input } from 'motadata-react-library'

size: 'sm' | 'md' | 'lg'
hasError: boolean
label: string
error: string
helperText: string
startAdornment: ReactNode
endAdornment: ReactNode
// Extends all native <input> props

<Input
  label="Email"
  type="email"
  placeholder="user@example.com"
  hasError={!!errors.email}
  error={errors.email?.message}
  startAdornment={<Icon name="mail" size="sm" />}
/>
```

### Textarea

```typescript
import { Textarea } from 'motadata-react-library'

size: 'sm' | 'md' | 'lg'
hasError: boolean
label: string
error: string
helperText: string
minRows: number
maxRows: number
showCharCount: boolean
maxLength: number
```

### Select

```typescript
import { Select } from 'motadata-react-library'
import type { SelectOption } from 'motadata-react-library'

mode: 'single' | 'multiple'
size: 'sm' | 'md' | 'lg'
options: SelectOption[]
value: string | number | (string | number)[]
onChange: (value) => void
placeholder: string
searchable: boolean
clearable: boolean
isLoading: boolean
allowCreate: boolean
allowSelectAll: boolean
pills: boolean
disabled: boolean

interface SelectOption {
  value: string | number
  label: string
  description?: string
  disabled?: boolean
  icon?: ReactNode
  group?: string
}

<Select
  mode="single"
  options={roleOptions}
  value={selectedRole}
  onChange={setSelectedRole}
  placeholder="Select role"
  searchable
  clearable
/>
```

### Combobox

```typescript
import { Combobox } from 'motadata-react-library'

options: ComboboxOption[]
value: string
onChange: (value: string) => void
placeholder: string
searchPlaceholder: string
searchable: boolean
clearable: boolean
isLoading: boolean
emptyText: string
renderOption: (props: RenderOptionProps) => ReactNode
renderTrigger: (props: RenderTriggerProps) => ReactNode
```

### Checkbox

```typescript
import { Checkbox } from 'motadata-react-library'

variant: 'default' | 'card' | 'card-with-checkbox'
label: string
description: string
checked: boolean
onCheckedChange: (checked: boolean | 'indeterminate') => void
disabled: boolean
```

### Radio

```typescript
import { RadioGroup, RadioGroupItem } from 'motadata-react-library'

// RadioGroup props
value: string
defaultValue: string
onValueChange: (value: string) => void
orientation: 'horizontal' | 'vertical'
disabled: boolean

// RadioGroupItem props
value: string
disabled: boolean
id: string

<RadioGroup value={theme} onValueChange={setTheme}>
  <RadioGroupItem value="light" id="light" />
  <RadioGroupItem value="dark" id="dark" />
</RadioGroup>
```

### Switch

```typescript
import { MotadataSwitch } from 'motadata-react-library'

checked: boolean
onCheckedChange: (checked: boolean) => void
disabled: boolean
```

### OTPInput

```typescript
import { OTPInput } from 'motadata-react-library'

value: string
onChange: (value: string) => void
length: number          // Number of digits (default: 6)
inputType: 'tel' | 'text'
disabled: boolean
autoFocus: boolean
onComplete: (otp: string) => void
```

### Form (React Hook Form Integration)

```typescript
import { Form, FormField, FormLabel, FormControl, FormMessage, FormDescription } from 'motadata-react-library'

const form = useForm<FormValues>({ resolver: zodResolver(schema) })

<Form {...form}>
  <FormField
    name="email"
    render={({ field }) => (
      <>
        <FormLabel>Email</FormLabel>
        <FormControl>
          <Input {...field} placeholder="user@example.com" />
        </FormControl>
        <FormDescription>We will never share your email.</FormDescription>
        <FormMessage />
      </>
    )}
  />
</Form>
```

## Overlay Components

### Dialog

```typescript
import {
  Dialog, DialogTrigger, DialogContent, DialogHeader,
  DialogTitle, DialogDescription, DialogFooter, DialogClose
} from 'motadata-react-library'

open: boolean
defaultOpen: boolean
onOpenChange: (open: boolean) => void

<Dialog open={isOpen} onOpenChange={setIsOpen}>
  <DialogTrigger asChild>
    <Button>Open Dialog</Button>
  </DialogTrigger>
  <DialogContent>
    <DialogHeader>
      <DialogTitle>Confirm Action</DialogTitle>
      <DialogDescription>Are you sure?</DialogDescription>
    </DialogHeader>
    <DialogFooter>
      <DialogClose asChild><Button variant="outline">Cancel</Button></DialogClose>
      <Button onClick={handleConfirm}>Confirm</Button>
    </DialogFooter>
  </DialogContent>
</Dialog>
```

### Sheet

```typescript
import {
  Sheet, SheetTrigger, SheetContent, SheetHeader,
  SheetTitle, SheetDescription, SheetFooter, SheetClose
} from 'motadata-react-library'

// SheetContent props
side: 'top' | 'bottom' | 'left' | 'right'

<Sheet>
  <SheetTrigger asChild><Button>Open</Button></SheetTrigger>
  <SheetContent side="right">
    <SheetHeader><SheetTitle>User Details</SheetTitle></SheetHeader>
  </SheetContent>
</Sheet>
```

### Popover

```typescript
import { Popover, PopoverTrigger, PopoverContent } from 'motadata-react-library'

side: 'top' | 'bottom' | 'left' | 'right'
align: 'start' | 'center' | 'end'
sideOffset: number
```

### Tooltip

```typescript
import { TooltipProvider, Tooltip, TooltipTrigger, TooltipContent } from 'motadata-react-library'

<TooltipProvider delayDuration={300}>
  <Tooltip>
    <TooltipTrigger asChild><Button variant="icon">?</Button></TooltipTrigger>
    <TooltipContent side="top">Help text</TooltipContent>
  </Tooltip>
</TooltipProvider>
```

### DropdownMenu

```typescript
import {
  DropdownMenu, DropdownMenuTrigger, DropdownMenuContent,
  DropdownMenuItem, DropdownMenuSeparator, DropdownMenuLabel,
  DropdownMenuCheckboxItem, DropdownMenuRadioItem,
  DropdownMenuSub, DropdownMenuSubTrigger, DropdownMenuSubContent
} from 'motadata-react-library'

<DropdownMenu>
  <DropdownMenuTrigger asChild><Button variant="ghost">Actions</Button></DropdownMenuTrigger>
  <DropdownMenuContent>
    <DropdownMenuLabel>Actions</DropdownMenuLabel>
    <DropdownMenuItem onSelect={() => handleEdit()}>Edit</DropdownMenuItem>
    <DropdownMenuSeparator />
    <DropdownMenuItem onSelect={() => handleDelete()}>Delete</DropdownMenuItem>
  </DropdownMenuContent>
</DropdownMenu>
```

### HoverCard

```typescript
import { HoverCard, HoverCardTrigger, HoverCardContent } from 'motadata-react-library'

openDelay: number
closeDelay: number
```

### Toast

```typescript
import { Toast, toast } from 'motadata-react-library'

// Add <Toast /> to app root once. Then call:
toast('Message')
toast.success('User created successfully')
toast.error('Failed to save')
toast.warning('Session expiring soon')
toast.info('New update available')
toast.promise(saveUser(), {
  loading: 'Saving...',
  success: 'Saved!',
  error: 'Failed to save'
})
```

### Command (Command Palette)

```typescript
import {
  Command, CommandInput, CommandList, CommandEmpty,
  CommandGroup, CommandItem, CommandSeparator, CommandDialog
} from 'motadata-react-library'

<CommandDialog open={open} onOpenChange={setOpen}>
  <CommandInput placeholder="Search..." />
  <CommandList>
    <CommandEmpty>No results found.</CommandEmpty>
    <CommandGroup heading="Actions">
      <CommandItem onSelect={() => navigate('/users')}>Users</CommandItem>
    </CommandGroup>
  </CommandList>
</CommandDialog>
```

## Layout Components

### Flex

```typescript
import { Flex } from 'motadata-react-library'

as: ElementType
direction: 'row' | 'row-reverse' | 'col' | 'col-reverse'
wrap: 'wrap' | 'nowrap' | 'wrap-reverse'
justify: 'start' | 'end' | 'center' | 'between' | 'around' | 'evenly'
align: 'start' | 'end' | 'center' | 'baseline' | 'stretch'
gap: 'none' | 'xs' | 'sm' | 'md' | 'lg' | 'xl' | '2xl' | '3xl'
```

### Grid

```typescript
import { Grid } from 'motadata-react-library'

columns: 1-12 | 'auto'
rows: 1-6 | 'auto'
gap: GapSize
justify: 'start' | 'end' | 'center' | 'stretch'
align: 'start' | 'end' | 'center' | 'stretch'
```

### Stack

```typescript
import { Stack } from 'motadata-react-library'

direction: 'vertical' | 'horizontal'
gap: GapSize
align: 'start' | 'center' | 'end' | 'stretch'
justify: 'start' | 'center' | 'end' | 'between'
```

### Container

```typescript
import { Container } from 'motadata-react-library'

size: 'sm' | 'md' | 'lg' | 'xl' | 'full'
centered: boolean
```

### Separator

```typescript
import { Separator } from 'motadata-react-library'

orientation: 'horizontal' | 'vertical'
decorative: boolean
```

### ScrollArea

```typescript
import { ScrollArea, ScrollBar } from 'motadata-react-library'

orientation: 'horizontal' | 'vertical' | 'both'

<ScrollArea className="mdt-h-[400px]">
  {/* Long content */}
  <ScrollBar orientation="vertical" />
</ScrollArea>
```

### Resizable

```typescript
import { ResizablePanelGroup, ResizablePanel, ResizableHandle } from 'motadata-react-library'

direction: 'horizontal' | 'vertical'
defaultSize: number
minSize: number
maxSize: number
```

## Navigation

### Tabs

```typescript
import { Tabs, TabsList, TabsTrigger, TabsContent } from 'motadata-react-library'

// TabsList
variant: 'default' | 'underline' | 'card' | 'pills'
fullWidth: boolean

<Tabs defaultValue="general">
  <TabsList variant="underline">
    <TabsTrigger value="general">General</TabsTrigger>
    <TabsTrigger value="security">Security</TabsTrigger>
  </TabsList>
  <TabsContent value="general">General settings...</TabsContent>
</Tabs>
```

### Sidebar

```typescript
import {
  Sidebar, SidebarHeader, SidebarContent, SidebarFooter,
  SidebarSection, SidebarItem, SidebarCollapse, SidebarSearch
} from 'motadata-react-library'

collapsible: 'icon' | 'offcanvas'
variant: 'default' | 'floating' | 'inset'
side: 'left' | 'right'

<Sidebar collapsible="icon" variant="default">
  <SidebarHeader>{/* Logo */}</SidebarHeader>
  <SidebarSearch placeholder="Search..." />
  <SidebarContent>
    <SidebarSection>
      <SidebarItem>Dashboard</SidebarItem>
      <SidebarCollapse title="Settings">
        <SidebarItem>General</SidebarItem>
      </SidebarCollapse>
    </SidebarSection>
  </SidebarContent>
  <SidebarFooter>{/* User info */}</SidebarFooter>
</Sidebar>
```

### Toolbar

```typescript
import { Toolbar, ToolbarSection, ToolbarSpacer } from 'motadata-react-library'

orientation: 'horizontal' | 'vertical'
```

### Pagination

```typescript
import {
  Pagination, PaginationContent, PaginationItem,
  PaginationLink, PaginationPrevious, PaginationNext, PaginationEllipsis
} from 'motadata-react-library'
```

## Data Display

### Table

```typescript
import {
  Table, TableHeader, TableBody, TableRow,
  TableHead, TableCell, TableCaption
} from 'motadata-react-library'

<Table>
  <TableHeader>
    <TableRow>
      <TableHead>Name</TableHead>
      <TableHead>Email</TableHead>
    </TableRow>
  </TableHeader>
  <TableBody>
    <TableRow>
      <TableCell>John</TableCell>
      <TableCell>john@example.com</TableCell>
    </TableRow>
  </TableBody>
</Table>
```

### Icon

```typescript
import { Icon } from 'motadata-react-library'

name: IconName
size: 'xs' | 'sm' | 'md' | 'lg' | 'xl' | number
color: 'current' | 'primary' | 'secondary' | 'success' | 'destructive' | 'warning' | 'info' | 'muted'
```

### TagPill

```typescript
import { TagPill } from 'motadata-react-library'

variant: 'default' | 'soft' | 'outline'
size: 'sm' | 'md' | 'lg'
closable: boolean
onClose: () => void
icon: ReactNode
label: string
```

### Item

```typescript
import { Item } from 'motadata-react-library'

variant: 'default' | 'subtle' | 'ghost'
size: 'sm' | 'md' | 'lg'
selected: boolean
disabled: boolean
startContent: ReactNode
endContent: ReactNode
title: ReactNode
description: ReactNode
```

### Skeleton

```typescript
import { Skeleton } from 'motadata-react-library'

variant: 'default' | 'circle' | 'text'

<Skeleton className="mdt-h-4 mdt-w-[200px]" />
<Skeleton variant="circle" className="mdt-h-10 mdt-w-10" />
```

### Spinner

```typescript
import { Spinner } from 'motadata-react-library'

size: 'xs' | 'sm' | 'md' | 'lg' | 'xl'
color: same as Icon colors
```
