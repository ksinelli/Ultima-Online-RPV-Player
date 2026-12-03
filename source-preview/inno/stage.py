"""Stage Inno build inputs from the exact baseline source and independently reviewed binaries.
No installer is compiled here. No executable is extracted from the flagged setup.
"""
import argparse, hashlib, json, os, shutil, subprocess, tempfile
from pathlib import Path, PurePosixPath
ROOT = Path(__file__).resolve().parent
BASE = ROOT.parent / 'baseline'


def digest(p):
    with p.open('rb') as f: return hashlib.file_digest(f, 'sha256').hexdigest()


def verify(root, entries):
    root = root.resolve()
    for name, want in entries.items():
        n = PurePosixPath(name)
        if n.is_absolute() or '..' in n.parts or '\\' in name or ':' in name:
            raise ValueError('Unsafe manifest path: '+name)
        p = root / name
        if p.is_symlink() or not p.resolve().is_relative_to(root) or not p.is_file() or digest(p) != want:
            raise ValueError('Missing or changed input: '+name)


def source_manifest():
    m = json.loads((BASE/'assembly-inputs.json').read_text())
    verify(BASE/'payload-source', m['source_payload'])
    verify(BASE/'upstream-source', m['source_archives'])
    return m


def stage(binary_inputs):
    m = source_manifest()
    verify(binary_inputs, m['external_binary_runtime_inputs'])
    out = ROOT/'stage'
    include = ROOT/'staged-files.iss'
    if out.exists() or include.exists(): raise FileExistsError('Remove old staging output before rebuilding')
    with tempfile.TemporaryDirectory(dir=ROOT) as td:
        temp = Path(td)/'stage'; temp.mkdir()
        files = {}
        for root, entries in [(BASE/'payload-source',m['source_payload']), (binary_inputs,m['external_binary_runtime_inputs'])]:
            for name in entries:
                if name == 'Prepare_Runtime.cmd': continue # no separate manual setup flow
                target = temp/name; target.parent.mkdir(parents=True,exist_ok=True)
                shutil.copyfile(root/name,target); files[name]=target
        # Application behavior is unchanged; isolate only version-specific installation/data paths.
        for name in ['app/external_dotnet.py','replay/native_trial_v168.py','provision_runtime.py','installed.json','README.txt','SOURCE_NOTICE.txt']:
            p=files[name]; text=p.read_text(encoding='utf-8').replace('1.0.2','1.0.3')
            text=text.replace('Offline_RPV_Player_1.0.3_Source_TEST.zip','Offline_RPV_Player_1.0.3_Inno_Migration_Source.zip')
            if name=='README.txt':
                text=text.replace('custom parent','custom installation folder').replace('Check the preference removal box','Choose to remove saved preferences')
                text=text.replace('unknown or modified files','unknown files and modified replaceable MP3Sharp library')
            if name=='SOURCE_NOTICE.txt':
                text=text.replace('The uninstall procedure preserves modified files.', 'The uninstall procedure preserves modified MP3Sharp libraries and unknown user files.')
            p.write_text(text,encoding='utf-8')
        env=dict(os.environ,GOOS='windows',GOARCH='amd64',CGO_ENABLED='0',GOAMD64='v1')
        common=['windows_paths.go','install_safety.go']
        builds=[('Offline_RPV_Player.exe',['release_runtime.go',*common],['-ldflags=-H=windowsgui']),
                ('RPVRuntime.exe',['runtime_bridge.go','automatic_runtime.go',*common,'runtime_ownership.go','generated_cleanup.go','owned_windows.go','prerequisite_download.go','prerequisite_windows.go'],[])]
        for name,src,flags in builds:
            subprocess.run(['go','build','-trimpath',*flags,'-o',str(temp/name),*src],cwd=ROOT/'runtime',env=env,check=True)
            files[name]=temp/name
        manifest={name:digest(p) for name,p in sorted(files.items())}
        (temp/'release-manifest.json').write_text(json.dumps(manifest,indent=2),encoding='utf-8')
        files['release-manifest.json']=temp/'release-manifest.json'
        # Explicit entries only; never sweep user files or arbitrary build directory contents.
        lines=[]
        for name in sorted(files):
            path=PurePosixPath(name); parent=str(path.parent).replace('/','\\')
            dest='{app}'+('\\'+parent if parent!='.' else '')
            flags='ignoreversion'
            if name in ('installed.json','renderer/MP3Sharp.dll'): flags+=' uninsneveruninstall'
            lines.append(f'Source: "stage\\{name.replace(chr(47),chr(92))}"; DestDir: "{dest}"; Flags: {flags}')
        verify(temp,manifest)
        shutil.copyfile(temp/'RPVRuntime.exe',temp/'RPVPreflight.exe')
        temp.rename(out); include.write_text('\n'.join(lines)+'\n',encoding='utf-8')
        print(f'{len(manifest)} staged files verified; compile only on a reviewed Windows build machine.')

if __name__=='__main__':
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument('--check-source',action='store_true')
    p.add_argument('--binary-inputs',type=Path)
    a=p.parse_args()
    if a.check_source:
        m=source_manifest(); print(f"Verified {len(m['source_payload'])} source payload files and {len(m['source_archives'])} upstream source archives.")
    elif a.binary_inputs: stage(a.binary_inputs)
    else: p.error('Specify --check-source or --binary-inputs')
