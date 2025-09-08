VERY OVERLY SIMPLE AND HARD TO USE BUT TOTALLY FUNCTIONAL TODO LIST APPLICATION

This program will allow you to create your very own todo list within a command line.
it conveniently saves your tasks in the Tasks.json file.
dont worry, if the file doesn't exist the program will create one for you!
Tasks will have a description and a completion status.
I didn't add any colors to the display so you will have to read to figure out what you have left to do.

please do your best to enjoy! Though it may be difficult considering a pen and paper might be more effecient.

before we continue: Please remember to build the project before using any of the commands below so it works!
build command: go build

commands: list, add, complete, delete

List command:
usage: ./todo list
description: Will present you the currently created tasks.
example: ./todo list

add command:
usage: ./todo add -task=[task description here]
description: will create a new uncompleted task for you to complete in the real world
example: ./todo add -task="Feed the cats before they pee on the dirty clothes"

complete:
usage: ./todo complete -id=[task id number]
description: will set a currently made task to completed, be sure to use the list command to find out what id is set to each task.
example: ./todo list (find task id)
./todo complete -id=2

delete:
usage: ./todo delete -id=[task id number]
description: will delete a currently made task so you can avoid doing it in the real world with almost no consequences, probably.
example: ./todo list (find task id)
./todo delte -id=2

congratulations! You can now use the command line to create a task list and look like a hacker to your little brother who has no idea how computers
truley work.
