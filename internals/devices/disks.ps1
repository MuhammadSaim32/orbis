$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)

$disks = foreach ($disk in (Get-CimInstance -ClassName Win32_DiskDrive | Sort-Object Index)) {
    $partitions = Get-CimAssociatedInstance -InputObject $disk -Association Win32_DiskDriveToDiskPartition
    $volumes = foreach ($partition in $partitions) {
        Get-CimAssociatedInstance -InputObject $partition -Association Win32_LogicalDiskToPartition
    }
    [PSCustomObject]@{
        Index = $disk.Index
        Manufacturer = $disk.Manufacturer
        Model = $disk.Model
        Size = $disk.Size
        Volumes = @($volumes | Where-Object { $_.Size -gt 0 -and $null -ne $_.FreeSpace } |
            Sort-Object DeviceID -Unique | Select-Object Size, FreeSpace)
    }
}
ConvertTo-Json -InputObject @($disks) -Depth 4 -Compress
