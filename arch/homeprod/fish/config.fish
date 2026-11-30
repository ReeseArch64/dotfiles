# HomeProd: sessão interativa de uma VPS Arch Linux.
if not status is-interactive
    return
end

fish_add_path -g "$HOME/.local/bin" "$HOME/.cargo/bin"

if command -q mise
    mise activate fish | source
end

if set -l gpg_tty (tty 2>/dev/null)
    set -gx GPG_TTY "$gpg_tty"
end

function fish_greeting
    if not command -q fastfetch
        return
    end
    set -l config_dir "$HOME/.config"
    if set -q XDG_CONFIG_HOME; and string match -q '/*' -- "$XDG_CONFIG_HOME"
        set config_dir "$XDG_CONFIG_HOME"
    end
    set -l config "$config_dir/fastfetch/config.jsonc"
    if not test -r "$config"
        fastfetch --logo arch
    else if command -q chafa; and test -r "$HOME/.face"
        fastfetch --config "$config" --logo-type chafa --logo "$HOME/.face"
    else
        fastfetch --config "$config"
    end
end

if command -q col; and command -q bat
    set -gx MANROFFOPT -c
    set -gx MANPAGER "sh -c 'col -bx | bat -l man -p'"
end

if command -q eza
    alias ls='eza --group-directories-first'
    alias ll='eza -al --group-directories-first'
else
    alias ll='ls -alh'
end

alias upgrade='sudo pacman -Syu'
