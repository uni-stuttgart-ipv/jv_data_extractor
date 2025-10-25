export const files: FileInfo[] = $state([]);

export class FileInfo {
    path: string;
    label: string;
    
    constructor(path: string) {
        let label = path;
        let path_parts = path.split("\\");
        if (path_parts.length > 0) {
            label = path_parts.pop()!;
            let ext = label?.lastIndexOf(".");
            if (ext > -1) {
                label = label.substring(0, ext);
            }
        }

        this.path = path;
        this.label = $state(label);
    }
}