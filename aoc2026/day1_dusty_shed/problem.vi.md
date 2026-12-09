# Ngày 1: Nhà kho bụi bặm

"Bạn biết đấy, thời tiết dạo này thật tệ phải không?" Cô yêu tinh gần như giữ không nổi chiếc mũ trên đầu khi dẫn bạn sâu hơn vào vùng ngoại ô của khu phức hợp Bắc Cực. "Máy bay đã không thể bay được một thời gian, nghĩa là chúng ta sắp cạn vật tư. Nếu không sớm có linh kiện mới, chúng ta sẽ không kịp làm hết quà Giáng sinh!"

Cô rẽ qua một góc và hướng về một tòa nhà mà bạn chưa từng vào. "Tất nhiên, chúng ta không phải lúc nào cũng dùng máy bay." Bạn suýt vấp phải một thanh kim loại dài khi cô từ từ đẩy mở cánh cửa gỉ sét ở bên hông tòa nhà. Mắt bạn mất một lúc mới quen với bóng tối; lúc đầu, bạn chỉ thấy bụi và mạng nhện.

"Điều đó dẫn chúng ta đến kế hoạch dự phòng." Cuối cùng bạn cũng nhận ra cỗ máy lớn ở giữa phòng: đó là một chuyến tàu Giáng sinh khổng lồ! Các yêu tinh đang vội vã dọn dẹp, sắp xếp, chất hàng và chuẩn bị cho tàu khởi hành ngay lập tức.

Cô yêu tinh cẩn thận dẫn bạn qua đám hỗn loạn. "Có một mạng lưới đường ray cũ nối đến các cơ sở quan trọng gần đây, đủ để chúng ta lấy những thứ cần thiết, nếu bạn nhanh tay." Rõ ràng, các yêu tinh đã quyết định rằng bạn sẽ là người đi làm nhiệm vụ này.

Để cứu Giáng sinh, các yêu tinh cần bạn mang về những vật tư họ cần trước ngày 12 tháng 12.

Chỉ còn sáu loại đồ vật nữa mà các yêu tinh cần tìm và chất lên tàu trước khi nó có thể rời đi. Tất cả thùng, bình chứa, hộp và thùng đựng đều được dán nhãn bằng mã ID của loại hàng bên trong; các yêu tinh còn tìm được danh sách mã ID của từng container (chính là dữ liệu đầu vào của bạn) để bạn tham khảo.

Thật không may, dù từng có một hệ thống quản lý kho hàng rất cẩn thận, các hồ sơ đó đã bị thất lạc, nên không ai còn nhớ mỗi mã ID thực sự có nghĩa là gì.

Bạn đến gần một nhóm yêu tinh đang tìm kiếm các *contraption*, *gizmo* và *apparatus*. Họ đã lục tung hàng trăm thùng hàng mà không có kết quả, nhưng một yêu tinh nhớ rằng trước đây họ từng có rất nhiều *apparatus*, *gizmo* và *contraption*.

Có lẽ có cách nhanh hơn để tìm thứ họ cần: xác định ba mã ID xuất hiện nhiều nhất trong danh sách. Ví dụ:

```
57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
```

Trong danh sách này, ba mã ID xuất hiện nhiều nhất là `76`, `57` và `43`. Chắc chắn đây chính là mã của các *gizmo*, *contraption* và *apparatus*! (Nhân ba mã này với nhau được `186276`.)

Hãy phân tích danh sách ID của bạn. Bạn thu được kết quả gì khi nhân ba mã ID xuất hiện nhiều nhất với nhau?

--- Part Two ---
Thật tuyệt! Các yêu tinh nhanh chóng tìm được tất cả *contraption*, *apparatus* và *gizmo* mà họ cần.

Trong lúc những thứ đó đang được chất lên tàu, bạn đi giúp các yêu tinh tìm ba loại đồ vật còn lại mà họ cần: *thingamabob*, *thingamajig* và *screw*. Một yêu tinh mơ hồ nhớ rằng ông nội cô từng phàn nàn về việc mỗi lần cần một *thingamajig*, *thingamabob* hay *screw*, ông đều phải đi bộ xuyên qua cả nhà kho, vì lúc nào số thùng chứa loại đó cũng rất ít.

Lần này, bạn cần xác định ba mã ID ít xuất hiện nhất trong danh sách. Trong danh sách ví dụ ở trên, ba mã ID ít xuất hiện nhất là `45`, `78` và `55`; nhân ba mã này với nhau được `193050`.

Hãy phân tích lại danh sách ID của bạn. Bạn thu được kết quả gì khi nhân ba mã ID xuất hiện ít nhất với nhau?

---

## Chú thích văn hóa và từ khó

- **Elf (yêu tinh):** Trong truyền thống Giáng sinh phương Tây, elf là những trợ lý của ông già Noel (Santa Claus), làm đồ chơi và quà ở xưởng tại Bắc Cực. Tiếng Việt thường dịch là "yêu tinh" hoặc "tiểu yêu". Ở Việt Nam, Giáng sinh là dịp lễ quen thuộc ở các đô thị và cộng đồng Công giáo, nhưng hình tượng elf ít gặp hơn.
- **North Pole (Bắc Cực):** Trong văn hóa Giáng sinh, đây là "quê hương" của ông già Noel và xưởng sản xuất quà.
- **Christmas train (tàu Giáng sinh):** Ý tưởng tàu hỏa chở quà trong đêm Giáng sinh, gợi nhớ đến các câu chuyện thiếu nhi kiểu *The Polar Express*.
- **Dusty shed (nhà kho bụi bặm):** *Shed* là nhà kho nhỏ hoặc xưởng lán, không phải tòa nhà lớn.
- **Backup plan (kế hoạch dự phòng):** Cách nói quen thuộc trong công việc, nghĩa là phương án thay thế khi phương án chính không khả thi.
- **Gizmo, contraption, apparatus:** Đều chỉ thiết bị hoặc đồ vật, nhưng sắc thái khác nhau. *Gizmo* là món đồ nhỏ, lạ mắt, tiện ích; *contraption* là cỗ máy kỳ quặc, chắp vá; *apparatus* là thiết bị chuyên dụng, nghiêm túc hơn. Mình giữ nguyên tiếng Anh vì đây là tên các món đồ bí ẩn trong câu chuyện.
- **Crates, tanks, boxes, bins:** Lần lượt là thùng gỗ lớn, bình/bể chứa, hộp và thùng đựng.
- **Thingamabob, thingamajig, screw:** Ba loại đồ vật còn lại, tên gọi chung chung kiểu *gizmo*. Mình giữ nguyên tiếng Anh vì đây là tên các món đồ trong câu chuyện.
- **Puzzle input (dữ liệu đầu vào của câu đố):** Trong Advent of Code, mỗi người có bộ dữ liệu riêng để giải.
- **Inventory management (quản lý kho hàng):** Quản lý và theo dõi tồn kho.
