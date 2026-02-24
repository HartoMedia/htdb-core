Record layout:

| Type          | Byte length                     |
|---------------|---------------------------------|
| Long          | 8                               |
| String        | defined length                  |
| Boolean       | 1                               |
| LocalDateTime | 8 (unix-epoch with nanoseconds) |
| Date          | 8                               |
| Float         | 8                               |
| textRef       | 8 (start uint32 + end uint32)   |

And everything has an additional 2 bytes in front of the data for metadata like the type, is deleted and if current or something like that.
