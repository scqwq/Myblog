#!/bin/sh
# Run as root on the Ubuntu server, with the dedicated notification public key.
set -eu
cd /root/Docker
test -r blogctl && test -r scripts/auto-update.py
test "$(id -u)" -eq 0
pubkey=${1:?Usage: sh scripts/setup-update-ssh.sh /root/myblog-notify.pub}
ssh-keygen -lf "$pubkey" >/dev/null
read -r kind key comment < "$pubkey"
if [ "$kind" != ssh-ed25519 ]; then echo '请提供专用的 Ed25519 公钥。' >&2; exit 1; fi
case "$key" in ''|*[!A-Za-z0-9+/=]*) exit 1 ;; esac

user=myblog-notify
if ! id "$user" >/dev/null 2>&1; then
    adduser --disabled-password --gecos '' "$user"
fi
home_dir=$(getent passwd "$user" | cut -d: -f6)
install -d -o "$user" -g "$(id -gn "$user")" -m 0700 "$home_dir/.ssh"
umask 077
auth="$home_dir/.ssh/authorized_keys"
line="restrict,command=\"/usr/bin/sudo -n /bin/sh /root/Docker/blogctl notify\" $kind $key"
touch "$auth"
if ! grep -Fqx "$line" "$auth"; then printf '\n%s\n' "$line" >> "$auth"; fi
chown "$user:$(id -gn "$user")" "$auth"
chmod 0600 "$auth"

rule=$(mktemp)
trap 'rm -f "$rule"' EXIT
printf '%s\n' "$user ALL=(root) NOPASSWD: /bin/sh /root/Docker/blogctl notify" > "$rule"
visudo -cf "$rule" >/dev/null
install -o root -g root -m 0440 "$rule" /etc/sudoers.d/myblog-notify

echo 'DEPLOY_KNOWN_HOSTS（服务器公钥，复制下一整行）：'
awk '{print "myblog-deploy", $1, $2}' /etc/ssh/ssh_host_ed25519_key.pub
