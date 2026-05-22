package biz

// GrabDeadlineMinutes is the minutes after grab by which work should start; recycle uses work_order.grab_deadline.
// Keep in sync with training/SOP wording (“抢单后 X 分钟内开工”).
const GrabDeadlineMinutes = 60
