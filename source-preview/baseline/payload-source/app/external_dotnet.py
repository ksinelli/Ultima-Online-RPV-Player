"""Resolve an app-local or existing Microsoft .NET 10 x64 runtime."""
import os, struct, subprocess
from pathlib import Path

def _candidates():
    local=os.environ.get('LOCALAPPDATA')
    if local and Path(local).is_absolute():
        yield Path(local)/'Offline RPV Player'/'release-1.0.2-data'/'dotnet-10'/'dotnet.exe'
    root=os.environ.get('ProgramW6432') or os.environ.get('ProgramFiles')
    if root and Path(root).is_absolute():
        yield Path(root)/'dotnet'/'dotnet.exe'

def _x64(path):
    try:
        with path.open('rb') as f:
            if f.read(2)!=b'MZ': return False
            f.seek(0x3c); offset=struct.unpack('<I',f.read(4))[0];f.seek(offset)
            return f.read(6)==b'PE\0\0\x64\x86'
    except (OSError,struct.error):return False

def _ready(host):
    if not _x64(host):return False
    env={k:v for k,v in os.environ.items() if not k.upper().startswith(('DOTNET_', 'CORECLR_'))}
    env.update(DOTNET_ROOT=str(host.parent), DOTNET_CLI_TELEMETRY_OPTOUT='1',DOTNET_MULTILEVEL_LOOKUP='0')
    try:
        r=subprocess.run([str(host),'--list-runtimes'],env=env,capture_output=True,text=True,timeout=20,creationflags=getattr(subprocess,'CREATE_NO_WINDOW',0),check=True)
    except (OSError,subprocess.SubprocessError):return False
    return any(line.startswith('Microsoft.NETCore.App 10.') for line in r.stdout.splitlines())

from functools import lru_cache
@lru_cache(maxsize=1)
def dotnet_host():
    for host in _candidates():
        if _ready(host):return host
    raise RuntimeError('Microsoft .NET 10 x64 Runtime is unavailable. Run Offline RPV Player Setup again to prepare missing dependencies.')

def require_dotnet():return dotnet_host()
