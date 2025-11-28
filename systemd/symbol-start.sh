#!/usr/bin/env bash
# Debugging test script called by udev

# File paths, to be customized as we need
logFile="/home/lieb/LogUdevExample.txt"

# Debugging info
echo -e "---\n"                             >> $logFile
date                                        >> $logFile
echo "Command '$4'"                         >> $logFile
echo "USB Device '$1' plugged in..."        >> $logFile
echo "Current symlinks (in /dev dir): "$2   >> $logFile
echo "Name of the device node: "$3          >> $logFile
echo "Vendor ID: "$ID_VENDOR_ID             >> $logFile
echo "Model ID: "$ID_MODEL_ID               >> $logFile
echo "Environment \$PATH var: " $PATH       >> $logFile
echo -e "---\n"                             >> $logFile
echo "Full list of environment variables:"  >> $logFile
printenv                                    >> $logFile
echo -e "---\n"                             >> $logFile

# Do other stuff...
exit 0
