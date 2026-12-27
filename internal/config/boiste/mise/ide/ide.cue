// Package ide holds the IDEs, one file for each: an IDE of the Host works in the
// sandbox over SSH ("vscode", "jetbrains", "zed"), or an editor runs in the
// sandbox ("neovim", "emacs"). An IDE is used like a preset: it mounts volumes
// for the data that must survive a rebuild, and opens hosts at run time. No IDE
// was run on a MicroVM. Give each volume to one IDE only.
//
// The choice: VS Code, IntelliJ (JetBrains) and Neovim are high in the Stack
// Overflow Developer Survey 2025, and Zed is in it. The fifth is Emacs and not
// Helix: Emacs was in the 2024 survey, Helix was not found in 2025.
package ide
