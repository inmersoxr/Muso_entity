"""Patch only pinned local xst to add bounded stdio for a trusted Muso module."""
import pathlib, sys
folder=pathlib.Path(sys.argv[1])
p=folder/"xs/tools/xst.c"
s=p.read_text()
key="void fxBuildAgent(xsMachine* the) \n{"
native=r'''
/* Muso portability adapter: bounded JSON-lines reading for trusted local code. */
static void fx_muso_readLine(xsMachine* the)
{
	char line[65538];
	if (!fgets(line, sizeof(line), stdin)) {
		if (ferror(stdin))
			xsUnknownError("Muso stdin read failed");
		xsResult = xsNull;
		return;
	}
	size_t size = strlen(line);
	if (size > 65536 || (size == sizeof(line) - 1 && line[size - 1] != '\n')) {
		if (line[size - 1] != '\n') {
			int ch;
			do { ch = fgetc(stdin); } while (ch != EOF && ch != '\n');
		}
		xsRangeError("Muso stdin line exceeds 64 KiB");
		return;
	}
	while (size && (line[size - 1] == '\n' || line[size - 1] == '\r'))
		line[--size] = 0;
	xsResult = xsString(line);
}
'''
hook='slot = fxNextHostFunctionProperty(the, slot, fx_print, 1, xsID("print"), XS_DONT_ENUM_FLAG);'
main='\nint main(int argc, char* argv[]) \n#endif\n{'
assert all(s.count(x)==1 for x in (key,hook,main)), "Unexpected version or already patched"
s=s.replace(key,native+"\n"+key).replace(hook,hook+'\n\tslot = fxNextHostFunctionProperty(the, slot, fx_muso_readLine, 0, xsID("readLine"), XS_DONT_ENUM_FLAG);').replace(main,main+"\n\tsetvbuf(stdout, NULL, _IOLBF, 0);")
p.write_text(s)
