package lb
import "la-boiste.dev/boiste/mise"
name: "t-dot"
sandbox: mise.#Sandbox & {#mise: {
	dotfiles: repository: "https://github.com/priya/dotfiles"
	tools: neovim: "0.11.5"
}}
