# UI Library (WIP)

The UI library is currently in development as part of Vuelto's Box2D hierarchy system. This document outlines the planned structure and current scope.

## 📦 Current Structure

The UI module is built upon the Box2D foundation and will follow this structure:

### Context
- Manages the entire UI state including themes, layouts, and resolution settings
- Provides common utilities used across all UI elements

### Layouts
- Grid layouts for structured content arrangement
- Flexbox-style flexible layouts
- Absolute positioning system

### Elements (Buttons, Text, Inputs, etc.)
- **Base Element**: Common properties like anchors, children, states
  - Anchors: Position and size constraints within containers
  - Children: Nested UI elements in hierarchy
  - States: Pressed, hovered, focused, disabled states
  
- **Text Element**: Text rendering with support for fonts, colors, line wrapping
- **Button Element**: Interactive buttons with click handling and state management
- **Input Element**: Text input fields with character limits and event handling

### Resolution-Aware
- Automatic scaling based on display resolution
- DPI adjustments for crisp text rendering

### NDC (Normalized Device Coordinates)
- Support for NDC-based positioning (0 to 1 coordinate system)
- Useful for responsive layouts that adapt to different screen sizes
