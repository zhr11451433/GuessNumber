https://roadmap.sh/projects/number-guessing-game

你需要制作一个简单的猜数字游戏，电脑随机选择一个数字，用户必须猜出来。用户将获得有限次数的猜测机会。如果用户猜对了数字，游戏结束，用户获胜。否则，游戏将持续进行，直到用户失去机会。

要求
这是一个基于CLI的游戏，所以你需要用命令行来操作游戏。游戏应按以下方式进行：

游戏开始时，应显示欢迎信息及游戏规则。

计算机应随机选择1到100之间的数字。

用户应选择难度等级（简单、中等、困难），这将决定他们猜出该号码的次数。

用户应该可以输入自己的猜测。

如果用户猜对，游戏会显示祝贺信息及猜出次数。

如果用户猜测错误，游戏应显示提示该数字是否大于或小于用户猜测。

游戏应当用户猜对数字或机会耗尽时结束。

以下是游戏的示例输出：

明文

Welcome to the Number Guessing Game!
I'm thinking of a number between 1 and 100.
You have 5 chances to guess the correct number.
Please select the difficulty level:
1. Easy (10 chances)
2. Medium (5 chances)
3. Hard (3 chances)
Enter your choice: 2
Great! You have selected the Medium difficulty level.
Let's start the game!
Enter your guess: 50
Incorrect! The number is less than 50.
Enter your guess: 25
Incorrect! The number is greater than 25.
Enter your guess: 35
Incorrect! The number is less than 35.
Enter your guess: 30
Congratulations! You guessed the correct number in 4 attempts.
为了让游戏更有趣，你可以添加以下功能：

允许用户多次游玩游戏（即持续玩到用户决定退出）。你可以通过询问用户每轮结束是否想再玩来实现。

添加计时器，看看用户猜数字需要多长时间。

实现一个提示系统，如果用户卡关时能提供线索。

记录用户的高分（即在特定难度下猜测该数字的最少尝试次数）。
