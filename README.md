# Barcode Reader Daemon
Most handheld barcode scanners emulate a USB/PS-2 keyboard. This makes for simple attachment to a PC but there are limitations to this approach. Since it emulates a keyboard, there is no special driver required but this also requires the user to be careful where the input focus is set when the reader is operating. What works reasonably well for a point of sale (POS) system where there is little to no keyboard input, it can wreak havoc on a desktop as ISBN codes get entered anywhere in the GUI that has the current focus. Users must first left-click into the form entry field in the correct window first, something we all forget from time to time.

Direct keyboard emulation is also an exploit point for services like information Kiosks. All it takes for an exploit is to scan a code that contains a ^C that will, as all console keyboards will do, interrupt the program. This will either crash the kiosk or grant an attacker open access to the rest of the system.

The goal of this project is to have a USB barcode scanner work independently
of the event system by capturing the reader as soon as it is plugged in and to redirect its input away from keyboard emulation and into a separate, isolated file in the `/dev` directory. The barcode reader just becomes a source of arbitrary text that a program can just read like any regular file.

## How it works
In simplest terms, when a barcode scanner is plugged into a USB, the system recognizes it and starts a background process to do the work. The process first creates and opens the appropriately named FIFO file in the `/dev` directory and then waits for another process to open the read end of the FIFO file. Once this second process successfully opens the FIFO, the background process opens and captures the scanner device. This removes the scanner from the GUI input system for exclusive access by the background process. It then waits for input from the scanner and processes the emulated keystrokes from the scanner and translates them into text for the destination process to read.

The reading process handles its input just as if it was reading from the keyboard except that instead of reading from the keyboard as its standard input, it reads from the file in the `/dev` directory. This would be no different than reading its standard input if has been attached to a pipe instead of the keyboard.

Once the reading program closes its input, the background process resets everything and waits for the next reader. This will continue until the scanner is disconnected from the system. Unplugging the scanner does the right hotplug thing and closes the FIFO file, generating an EOF error to the reader. This typically caused the user application to exit. It also releases all the resources back to the system.

### The Fine Print
The background process reads input device "events" just like the GUI windowing system or the kernel's command console. An event, say for the letter 'A' is a series of "events" that report that the "shift key" has been pressed down followed by the 'a' key being pressed down. There are also equivalent release events for this one character. All of this is normally handled inside the kernel and windowing system. The background process emulated only a portion of what the windowing system does. For example, 'Meta' or 'Function' keys are ignored. Basically, it only emulates the basic QWERTY keyboard printable characters and the 'control' (non-printable) characters. This is all that is needed for a barcode scanner. It also does not do typical keyboard functions like 'N-key rollover' or repeated characters by holding down the key for a period of time. Barcode scanners don't do these kinds of things so the emulator functions don't process them.

The emulation also just emulates a standard US-Ascii keyboard whereas Linux and the windowing system can handle any and all language keyboards and full UTF-8 character sets. This is adequate for the various UPC, EAN, and ISBN labels. QR and other codes may also generate web URLs but these too are US-ASCII with escape conventions for both the non-printable and non-ASCII characters.

This project assumes the operating system is Linux (6.17.7 or later) and the windowing system is the *Wayland* graphics compositor. It could possibly run with the X11 windowing system on *FreeBSD* but I've not worked with any BSD variant in years so that has not been tested. Most current Linux distributions have already migrated to *Wayland* so this should not be a problem. It also depends on the Systemd 'init' system (Release 258 or later)for the device hotplug and background process handling. A 'headless' (no running GUI) system should also work since the keyboard input system is in the kernel/systemd.

## Building
The background process is written in GO. The installation also installs *udev* and systemd *unit* files that control the hotplug setup and teardown.

The **go-task** tool is used to manage building and installing.

* At the top level ```go-task build``` command will compile the background process.
* The ```go-task install``` command will install the program into the ```/usr/local/libexec``` directory. This requires ```sudo``` privileges.
* The ```go-task systemfiles``` command will install the *udev* and *unit* files for all three scanner configurations. This is probably not appropriate by itself since it installs everything, the ones for the Symbol scanner and both Tera scanner configurations. Those files and the install process are mostly an example of what must be done to make systemd properly configured to handle the hotplug/unplug events. Instead, use the install inside the ```systemd``` directory after creating the appropriate version of the files for your scanner.
* The ```go-task install-all``` command does everything.

These are the top level options and they install everything which is useful for testing but overkill for production. There is a way to more finely tune the install by running the following:

* Go to the subdirectory ```./barcoded/``` and run the command ```go-task install``` to install the background process in ```/usr/local/libexec```.
The ```go-task uninstall``` removes the executable.
* Go to the subdirectory ```./systemd/``` and run the command ```go-task``` which will list all the possible commands. For example, the command ```go-task install-symbol``` will install the systemd files for a Symbol scanner.

These files are only operational for these two specific scanners. Their presence does not imply a product endorsement my me for either product. The service should run just fine with any similar product. In fact, I used an old HP keyboard to test more symbol streams that either of these scanners can produce. You will most likely have to modify these files for your use case. Consider them just working examples.

## All Things Scanner
I have two scanners. One is a Symbol LS-1902-T that I got from an Ebay store. It has a USB cable interface and emulates an HID keyboard. There is a *udev* rules file and a matching systemd *unit* file.

The other scanner is a more recent Tera HW0009 scanner I got from Amazon. It has 2.4GHz wireless and a charging cradle. There are two sets of *udev* and *unit* files, one for wireless through the cradle and one for a direct USB connection to the scanner. The Tera scanner has three hardware interfaces. The charging cradle has its own USB cable interface to the wireless dongle. The scanner itself, in addition to its 2.4GHz radio, has its own USB type B connector and a Bluetooth radio. I have tested both USB interfaces but, other than verifying that it could pair with my workstation, I have not tested the Bluetooth transport. I expect it to work. I have not worked on how to get its Bluetooth paring to match/hotplug with the input system because Bluetooth would not be as useful or simple for me as USB/Wireless at this point.

The *udev* and *unit* files allow both scanners to be used concurrently because I chose scanner specific filenames for the interfaces. Only one Tera USB connect is possible because of how the cradle+scanner work. That does not stop one from using two or more Tera scanners using any combination of interfaces.

### You Have to Program These Things.
There are all kinds of barcodes out there and, depending on which brand/model you have, you can scan anything with them. We won't go into the weeds on this because, when Amazon has 15 pages of products, it would be a fools errand. My use case is "read anything" but if the use case is a business use, the user should/will program the scanner to only scan, say, UPC or ISBN codes.

There is one case where the background process comes into play. The scanner can be programmed to have a specific *suffix* or no suffix at all for its output. The decode logic does not care and what comes in goes out exactly as would be expected because it is emulating a keyboard - with the exception of the *ENTER* key either from the QWERTY keyboard or the number pad. Some applications do not use a line/field terminator or use *TAB* or a space or simply count the number of characters. The scanner, emulating a keyboard usually emits a "carriage return" code but the emulator emits a "line feed" character which matches UNIX/Linux keyboard and file behavior. This means that if the scanner is programmed to emit a CR code, it will be a NF by the time a client program reads it. This behavior can be changed in the key translation maps in the code.

# Development Notes

The background process emulates a basic US-ASCII 108 key keyboard. This does not include keys like the multi-media or function keys. The target device is a 1D/2D scanner. It also does not handle the Meta/Alt/Command modifier keys common to modern keyboards. It only processes the printable QWERTY set with either the *shift* or *control* modifier keys given that this keyboard input only generates one character of output. This behavior can be changed by adding/editing fields in the key map located in ```./scanner/querty.go```. The decode logic can handle "chorded", e.g. \<control>\<shift>X, if the appropriate map entry is created. These types of keys along with the function keys are either multiple character sequences or, more likely, something handled deep inside the input system of the GUI. Be aware that multi-character sequences can be tricky especially since Linux uses UTF-8 encoding which is also multi-character. In other words, there be dragons...

The background process ```barcoded``` is written in the GO language. These notes will not discuss setting up a GO development environment. There is plenty of online documentation in all forms for that.  The code is simple and straightforward and uses little to no GO or Linux magic beyond some of the bits in *udev*

## UDEV and Systemd Magic
Some of the links in the references cover parts of this topic. Like so much on the 'Net, some things never go away, especially obsolete documentation... This section discusses how I got things to work using Systemd release 258. There was a time not too long ago when some Systemd functionality was still in flux as it included its replacement for the *udev* server. Those interfaces are stable now but some of the documentation and blog entries are dated.

There are two functions of Systemd that must work together to set up the background process when these USB devices are connected. We will first look at the *udev* rules file because that is where the triggering events start. We will examine the rules file that will trigger when the Tera barcode scanner is plugged in.

```
# Tera HW0009 Barcode Scanner cradle

# add starts daemon
SUBSYSTEM=="input", KERNEL=="event*", ACTION=="add",\
    ATTRS{idVendor}=="0581", ATTRS{idProduct}=="011a",\
    SYMLINK+="input/TeraCrRAW",\
    TAG+="systemd",\
    ENV{SYSTEMD_WANTS}="tera_cr_barcode.service"

# remove tells systemd to stop (send SIGTERM) to the daemon
SUBSYSTEM=="input", ACTION=="remove",\
    ATTRS{idVendor}=="0581", ATTRS{idProduct}=="011a",\
    RUN+="/usr/bin/systemctl stop tera_cr_barcode.service"
```
The first thing we need to look for is the device itself. Obviously, the first thing to do is plug it in. Works better that way for some reason...
The next step is to find out what the USB vendor and product IDs are. The ```lsusb``` program is a good place to start.
```
$ lsusb
Bus 001 Device 001: ID 1d6b:0002 Linux Foundation 2.0 root hub
...
Bus 001 Device 014: ID 1df7:3020 SDRplay RSPduo
Bus 001 Device 048: ID 0581:011a Racal Data Group 
...
Bus 004 Device 001: ID 1d6b:0003 Linux Foundation 3.0 root hub
```
I have stripped out most of the output below for my system so we can see the important stuff. The ID of our device is the ```0581:011a```. This is the vendor ID followed by the product ID. These are unique across the USB space. The ```0581``` is *Racal Data Group*, probably the vendor of the USB to wireless part. The ```011a``` matches the cradle. The direct USB connection has a ```0115``` product ID. This is how we find the device. We then look at what *udev* created when the scanner was plugged in. But first, we have to find out which event file was created. Note that the scanner can be attached to the system already as an input (keyboard) device. The file will be created in ```/dev/input```. The easiest way to find out is to do the command, insert the device, and then the command again to see what changed...
```
ls -l /dev/input
total 0
drwxr-xr-x. 2 root root     260 Dec 16 14:00 by-id
drwxr-xr-x. 2 root root     500 Dec 16 14:00 by-path
...
crw-r--r--. 1 root input 13, 80 Dec 16 14:00 event16
```
Again, I've stripped out the unimportant stuff. We see that ```event16``` is the new file. We now want to know what ```udev``` did to create it. We find this by using the ```udevadm``` command.
```
# udevadm info -a /dev/input/event16

Udevadm info starts with the device specified by the devpath and then
walks up the chain of parent devices. It prints for every device
found, all possible attributes in the udev rules key format.
A rule to match, can be composed by the attributes of the device
and the attributes from one single parent device.

  looking at device '/devices/pci0000:00/0000:00:14.0/usb1/1-6/1-6:1.0/0003:0581:011A.00EB/input/input209/event16':
    KERNEL=="event16"
    SUBSYSTEM=="input"
    ...
    ATTR{power/runtime_suspended_time}=="0"

  looking at parent device '/devices/pci0000:00/0000:00:14.0/usb1/1-6/1-6:1.0/0003:0581:011A.00EB/input/input209':
    KERNELS=="input209"
    SUBSYSTEMS=="input"
    DRIVERS==""
    ATTRS{capabilities/abs}=="0"
    ...
    ATTRS{capabilities/sw}=="0"
    ATTRS{id/bustype}=="0003"
    ATTRS{id/product}=="011a"
    ATTRS{id/vendor}=="0581"
    ATTRS{id/version}=="0110"
    ATTRS{inhibited}=="0"
    ATTRS{name}=="HID 0581:011a"
    ...
    ATTRS{properties}=="0"
    ATTRS{uniq}==""
    ...
```
We see three things of interest. Obviously, 
```
    ATTRS{id/vendor}=="0581"
    ATTRS{id/version}=="0110"
```
matches the vendor and product IDs. But there is more. I have trimmed out the additional "parents" because it is a long chain. Each parent is the result of an event occurring between the kernel and the *udev* service, the last event being the first displayed and the last displayed being the first event when the hardware was detected. We have to pick the right one. If we look at the *udev* rules above, we see two rules, one with an ```ACTION="add"``` and a second one with a ```ACTION="remove"```. Both of them have the ```ATTRS{idVendor}=="0581", ATTRS{idProduct}=="0115",``` line so those actions get the qualified match. This matches what we discovered. But if we leave just those two matches, we can potentially trigger multiple rules. This is where the ```KERNEL=="event*"``` qualifier comes in. Only the last event has the line ```KERNEL=="event16"``` line. The "*" is a wildcard match because we don't know which event number will be assigned, i.e. you may/will get a different number depending on what is plugged in. The

 ```./systemd/symbol-start.sh```

script is useful to check this out. If you don't see its output, something is wrong in the IDs. If you see it run more than one time, it is not qualified enough. The end of all this work is the
```
   SYMLINK+="input/TeraUSBRAW"
```
line in the "add" rule which creates a symlink to the event file, in this case ```event16```. We leave the mode of the file as is because the background process runs with superuser privileges just like the other services that use the input system. There are examples in the references that also change the access mode but that is because they are accessing the scanner directly whereas we are not.

Now for the interesting part. How does the *udev* side of the house coordinate with the systemd *service* side? One would suspect that a

 ```
 RUN+="/usr/bin/systemctl start tera_usb_barcode.service"
 ```
 
directive like in the "remove" action would do it. While I found that to be true for the Tera cradle rules, the Symbol scanner and the directly connected Tera scanner "timed out". In other words, it is all in the timing... There needs to be a closer linkage and that is where the next two lines that replace the ```RUN+="..."``` come in. We reverse which side depends on the other with
```
    TAG+="systemd",\
    ENV{SYSTEMD_WANTS}="tera_cr_barcode.service"
```
This tells the *udev* service that this rule applies to systemd and it passes on the service, ```tera_cr_barcode.service``` that it wants. The *wants* directive is the part of a *unit* file that defines the relationships between services and other services and devices.

So that is it. The magic. But there is one more thing.

Regular old Systemd services run until whenever. We want to stop the background process when the scanner is unplugged. This is where the second rule comes in. On a "remove" of this device, we run the ```systemctl``` command to tell ```systemd``` to stop the service we requested when the scanner got plugged in.

All of this got my scanners to work. If you go off to Amazon and get this Tera scanner or find my listing on Craigslist and buy my now "surplus to my needs" Symbol scanner, you are good to go. Otherwise, here is an explanation of the magic to help get yours up and running.

## Demo Program

There is a demo program included. It is a very simple program that opens the FIFO file managed by the background process and reads codes, one per line. This illustrates how to handle the end of line issue discussed above. Note that the NF line terminator is also returned and, in this case, it gets trimmed before the barcode is printed to the console. This is a common practice. Again, how the scanner is programmed determines how it must be read.

My use case is an ISBN reader that I can use to look up book titles on Google Books and to decode the QR codes that are everywhere. Of course, there is the "app" I can run on my phone but if I scan that code on my Linux laptop/workstation I not only know where the URL would send me but I also that there is no "app" that can scrape stuff and pack it off to somewhere on the dark web.
# References

This is a list of web sites that I consulted while developing this. There are useful bits in each of them.

https://github.com/ktolstikhin/barcode-scanner
https://github.com/pteich/usbsymbolreader
https://github.com/vpatron/barcode_scanner_python
https://medium.com/@dynamicy/stop-trusting-dev-ttyusb0-using-udev-rules-for-stable-device-naming-on-linux-adc878f19ee9
https://github.com/sstallion/go-hid
https://www.baeldung.com/linux/shell-run-script-usb-plugged
https://lars.ingebrigtsen.no/2025/07/25/how-do-i-make-gnome-shell-under-wayland-ignore-an-input-device/
https://stackoverflow.com/questions/41995349/why-does-ioctlfd-eviocgrab-1-cause-key-spam-sometimes
https://linuxvox.com/blog/accessing-keys-from-linux-input-device/
