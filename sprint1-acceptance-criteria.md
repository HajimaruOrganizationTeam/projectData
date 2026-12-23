# Sprint 1 Acceptance Criteria

This file mirrors the current detailed acceptance criteria from the corresponding Confluence pages. Read the relevant section before implementing or reviewing a page.

---

# Landing

# Landing Page

**Sprint:** 1 - Setup and Authorization

**Design-Reference:** [Figma Design](https://www.figma.com/design/3S0Es1W5bACmqbZnx5CnsE/JobFinderProject?node-id=14-927&p=f&t=X7US06QKkxu7Ovkq-0)

## Universal Acceptance Criteria

## Scenario 1: เปิดหน้า Landing

Given ผู้ใช้ยังไม่ได้ระบุสิทธิ์หรือ Role  

When ผู้ใช้เปิด endpoint `/landing`  

Then ระบบต้องแสดงหน้า Landing สำเร็จ  

And หน้า Landing ต้องตรงตาม Figma Design บน Desktop

## Scenario 2: แสดงส่วนหลักของหน้า Landing

**Given** ผู้ใช้อยู่ที่หน้า Landing  

**When** หน้าโหลดเสร็จ  

**Then** ผู้ใช้ต้องมองเห็น Section “I’m looking for work” และ “I’m hiring” อย่างชัดเจน  

**And** ต้องมองเห็นปุ่ม “Find a job” และ “Hiring Talent”

## Scenario 3: ไปหน้า Login ในบทบาท Job Seeker

**Given** ผู้ใช้อยู่ที่หน้า Landing  

**When** ผู้ใช้คลิก “Find a job”  

**Then** ระบบต้องนำผู้ใช้ไปยัง endpoint `/login`  

**And** ต้องกำหนด Role เริ่มต้นเป็น “Job Seeker”  

**And** Role ต้องถูกส่งผ่าน route state หรือ query parameter  

**And** ระบบต้องไม่บันทึกข้อมูลผู้ใช้ลง Database

## Scenario 4: ไปหน้า Login ในบทบาท Employer

**Given** ผู้ใช้อยู่ที่หน้า Landing  

**When** ผู้ใช้คลิก “Hiring Talent”  

**Then** ระบบต้องนำผู้ใช้ไปยัง endpoint `/login`  

**And** ต้องกำหนด Role เริ่มต้นเป็น “Employer”  

**And** Role ต้องถูกส่งผ่าน route state หรือ query parameter  

**And** ระบบต้องไม่บันทึกข้อมูลผู้ใช้ลง Database

## Scenario 5: สถานะและการใช้งานปุ่ม

**Given** ผู้ใช้มองเห็นปุ่ม “Find a job” และ “Hiring Talent”  

**When** ผู้ใช้เลื่อนเมาส์ กดปุ่ม หรือใช้คีย์บอร์ด  

**Then** ปุ่มต้องมีสถานะ hover, focus และ active ที่มองเห็นได้ชัดเจน  

**And** ผู้ใช้ต้องสามารถใช้งานปุ่มด้วยคีย์บอร์ดได้

## Scenario 6: การใช้ปุ่ม Back

**Given** ผู้ใช้เข้าหน้า Login จากหน้า Landing  

**When** ผู้ใช้กดปุ่ม Back ของเบราว์เซอร์  

**Then** ระบบต้องนำผู้ใช้กลับมายังหน้า Landing ได้อย่างถูกต้อง

## Scenario 7: Automation Testability

**Given** หน้า Landing ถูกพัฒนาเพื่อรองรับการทดสอบอัตโนมัติ  

**When** QA เรียกใช้งาน element ที่โต้ตอบได้หรือจำเป็นต่อการทดสอบ  

**Then** ทุก element ต้องมี `data-testid` ที่ไม่ซ้ำกัน  

**And** ค่า `data-testid` ต้องสื่อความหมาย คงที่ และไม่ซ้ำกันภายในหน้าเดียวกัน  

**And** อย่างน้อยต้องครอบคลุมปุ่ม ลิงก์ input ตัวเลือก Role ข้อความ validation สถานะ loading สถานะ error และ section หลัก

## Scenario 8: API และ Database Scope

**Given** ฟีเจอร์ Landing ต้องมีการเรียกใช้ API ในอนาคต  

**When** มีการเพิ่ม API  

**Then** API ต้องใช้ common base path `/api/v1.0/`  

**And** หน้า Landing ต้องไม่อ่านหรือเขียนข้อมูลลง Database

## Scenario 9: ขอบเขตอุปกรณ์

**Given** ผู้ใช้เปิดหน้า Landing  

**When** ใช้งานบนอุปกรณ์เป้าหมาย  

**Then** ระบบต้องรองรับ Desktop เท่านั้น  

**And** Mobile และ Tablet อยู่นอกขอบเขตของ Sprint นี้

---

# Login

# Login

**Sprint:** 1 - Setup and Authorization

**Design-Reference:** [Figma Design](https://www.figma.com/design/3S0Es1W5bACmqbZnx5CnsE/JobFinderProject?node-id=14-927&p=f&t=X7US06QKkxu7Ovkq-0)

## Universal Acceptance Criteria

## Scenario 1: เปิดหน้า Login

**Given** ผู้ใช้เปิดหน้า Login  

**When** ระบบประมวลผล endpoint `/login`  

**Then** ระบบต้องแสดงหน้า Login ตาม Figma Design บน Desktop  

**And** หากไม่มี Role จากหน้า Landing ระบบต้องกำหนดค่าเริ่มต้นของ Role อย่างชัดเจน และผู้ใช้ต้องเปลี่ยน Role ได้ตามกติกา

## Scenario 2: เลือก Role

**Given** ผู้ใช้อยู่ที่หน้า Login  

**When** ผู้ใช้เลือก Role  

**Then** ผู้ใช้ต้องเลือกได้เพียงหนึ่ง Role  

**And** Role ต้องเป็น “Job Seeker” หรือ “Employer”  

**And** ไม่สามารถยกเลิกการเลือกจนไม่เหลือ Role ได้  

**And** หากมาจากหน้า Landing ต้องใช้ Role เริ่มต้นตามปุ่มที่ผู้ใช้เลือก

## Scenario 3: กรอก Username หรือ Email

**Given** ผู้ใช้อยู่ที่หน้า Login  

**When** ผู้ใช้กรอก Username หรือ Email  

**Then** ระบบต้องรองรับทั้ง Username และ Email ที่ลงทะเบียนไว้  

**And** field นี้ต้องเป็น mandatory  

**And** ระบบต้อง trim ช่องว่างส่วนเกิน  

**And** หากกรอก Email ระบบต้องตรวจสอบรูปแบบ Email

## Scenario 4: Validation ของ Username หรือ Email

**Given** Username หรือ Email เป็น dirty field  

**When** ผู้ใช้ปล่อย field ว่างหรือกรอกข้อมูลไม่ถูกต้อง  

**Then** ระบบต้องแสดง inline error ใต้ input  

**And** สี error ต้องเป็น `#F54927`  

**And** ข้อความต้องเป็น “\*{fieldName} is required field”

## Scenario 5: กรอก Password

**Given** ผู้ใช้อยู่ที่หน้า Login  

**When** ผู้ใช้กรอก Password  

**Then** Password ต้องเป็น mandatory field  

**And** input ต้องแสดงเป็น Password โดยค่าเริ่มต้น  

**And** เมื่อผู้ใช้กด “show” input ต้องเปลี่ยนเป็น Text  

**And** ผู้ใช้ต้องสามารถซ่อน Password กลับเป็น Password ได้

## Scenario 6: Validation ของ Password

**Given** Password เป็น dirty field  

**When** ผู้ใช้ปล่อย Password ว่าง  

**Then** ระบบต้องแสดง inline error ใต้ input  

**And** สี error ต้องเป็น `#F54927`  

**And** ข้อความต้องเป็น “\*{fieldName} is required field”

## Scenario 7: Login ด้วยบัญชีปกติ

**Given** ผู้ใช้กรอก Username/Email, Password และเลือก Role ครบถ้วนและถูกต้อง  

**When** ผู้ใช้กดปุ่ม “Log in”  

**Then** ระบบต้องส่งคำขอ Login  

**And** ระหว่างส่งคำขอต้องแสดง loading state  

**And** ต้อง disable ปุ่มเพื่อป้องกันการ submit ซ้ำ  

**And** เมื่อสำเร็จต้องสร้างหรือบันทึก session/token  

**And** ต้องนำผู้ใช้ไปยังหน้าหลักตาม Role ที่เลือก

## Scenario 8: สถานะปุ่ม Log in

**Given** ผู้ใช้ยังกรอก mandatory field ไม่ครบ  

**When** หน้า Login แสดงผล  

**Then** ปุ่ม “Log in” ต้อง disabled  

**When** mandatory field ครบและถูกต้อง  

**Then** ปุ่ม “Log in” ต้อง enabled

## Scenario 9: Login ไม่สำเร็จ

**Given** ผู้ใช้กรอก Username/Email หรือ Password ไม่ถูกต้อง  

**When** ระบบส่งคำขอ Login  

**Then** ระบบต้องปฏิเสธการ Login  

**And** ต้องแสดงข้อความผิดพลาดที่เข้าใจได้  

**And** ต้องไม่เปิดเผยว่าบัญชีใดมีอยู่ในระบบ  

**And** ต้องไม่สร้าง session/token  

**And** ต้องไม่อัปเดต `use_status`

## Scenario 10: Role ไม่ตรงกับบัญชี

**Given** ผู้ใช้เลือก Role ไม่ตรงกับ Role ของบัญชี  

**When** ผู้ใช้กด “Log in”  

**Then** ระบบต้องปฏิเสธการ Login  

**And** ต้องแสดงข้อความแจ้งเตือน  

**And** ต้องไม่สร้าง session/token

## Scenario 11: Login ด้วย Google

**Given** ปุ่ม “Login with Google” พร้อมใช้งาน  

**When** ผู้ใช้คลิกปุ่ม  

**Then** ระบบต้องเริ่มกระบวนการ Login ผ่าน Google  

**And** ต้องตรวจสอบหรือผูกบัญชีกับ Role ก่อนสร้าง session  

**When** ผู้ใช้ยกเลิกหรือ Google Login เกิดข้อผิดพลาด  

**Then** ระบบต้องแสดงข้อความแจ้งเตือนและให้ผู้ใช้ลองใหม่ได้

## Scenario 12: Navigation

**Given** ผู้ใช้อยู่ที่หน้า Login  

**When** ผู้ใช้คลิก “forgot password?”  

**Then** ระบบต้องนำไปยัง `/forgotPassword`  

**When** ผู้ใช้คลิก “Register”  

**Then** ระบบต้องนำไปยัง `/register`

## Scenario 13: API Failure

**Given** Login API หรือการอัปเดต Database ล้มเหลว  

**When** ระบบประมวลผลคำขอ  

**Then** ระบบต้องแสดง error message  

**And** ต้องไม่แสดงผลเสมือนว่า Login สำเร็จ

## Scenario 14: Automation Testability

**Given** หน้า Login ต้องรองรับการทดสอบอัตโนมัติ  

**When** QA เรียกใช้งาน element ที่โต้ตอบได้หรือจำเป็นต่อการทดสอบ  

**Then** ทุก element ต้องมี `data-testid` ที่ไม่ซ้ำกัน  

**And** ค่า `data-testid` ต้องสื่อความหมาย คงที่ และไม่ซ้ำกันภายในหน้าเดียวกัน  

**And** อย่างน้อยต้องครอบคลุมปุ่ม ลิงก์ input Role selector validation message loading state error state และ section หลัก

## Scenario 15: API Specification

**Given** ระบบต้องเรียกใช้ Login API  

**When** ส่งคำขอ Login แบบปกติ  

**Then** ต้องใช้ `POST /api/v1.0/login`  

**And** Request body ต้องประกอบด้วย Role, Username หรือ Email และ Password  

**When** ส่งคำขอ Google Login  

**Then** Endpoint ต้องอยู่ภายใต้ `/api/v1.0/`  

**And** ต้องส่ง session/token เมื่อยืนยันตัวตนสำเร็จ หรือส่ง error response ที่ชัดเจน  

**And** API ต้องใช้ HTTP status code ที่เหมาะสมและ JSON response format ที่สอดคล้องกัน

## Scenario 16: Database Specification

**Given** ผู้ใช้ส่งคำขอ Login  

**When** ระบบตรวจสอบบัญชี  

**Then** ระบบต้องค้นหาจาก `username` หรือ Email  

**And** ต้องตรวจสอบ Role ให้ตรงกับ Role ที่เลือก  

**And** ต้องเปรียบเทียบ Password กับ password hash โดยไม่เก็บ Password แบบ plain text  

**When** Login สำเร็จ  

**Then** ระบบต้องอัปเดตคอลัมน์ `use_status` เป็น `1`  

**And** หากเป็น Google Login ต้องตรวจสอบหรืออ้างอิง `is_register_with_google` ตาม schema ของ Register  

**When** Login ไม่สำเร็จ  

**Then** ระบบต้องไม่อัปเดต `use_status` และไม่สร้าง session/token

## Scenario 17: ขอบเขตอุปกรณ์

**Given** ผู้ใช้เปิดหน้า Login  

**When** ใช้งานบนอุปกรณ์เป้าหมาย  

**Then** ระบบต้องรองรับ Desktop เท่านั้น  

**And** Mobile และ Tablet อยู่นอกขอบเขตของ Sprint นี้

---

# Register

# Register

**Sprint:** 1 - Setup and Authorization

**Design-Reference:** [Figma Design](https://www.figma.com/design/3S0Es1W5bACmqbZnx5CnsE/JobFinderProject?node-id=14-927&p=f&t=X7US06QKkxu7Ovkq-0)

## Universal Acceptance Criteria

## Scenario 1: เปิดหน้า Register

**Given** ผู้ใช้ต้องการสร้างบัญชีใหม่

**When** ผู้ใช้เปิด endpoint `/register`

**Then** ระบบต้องแสดงหน้า “Create your account” ตาม UI Design

**And** หน้า Register ต้องรองรับ Desktop เท่านั้น

**And** Mobile และ Tablet อยู่นอกขอบเขตของ Sprint นี้

## Scenario 2: แสดง Layout ของหน้า Register

**Given** หน้า Register โหลดสำเร็จ

**When** ผู้ใช้มองเห็นหน้าเว็บ

**Then** หน้าต้องแบ่งเป็น 2 ส่วนอย่างชัดเจน

**ส่วนซ้าย — Brand/Marketing panel**

- แสดง Logo และชื่อ “Project RoLe”
- แสดงป้าย “WORK THAT FITS YOUR LIFE”
- แสดงหัวข้อ “A fresh start for your next chapter.”
- แสดงข้อความอธิบายการสร้างบัญชี
- แสดงกล่อง “Make the right connection”
- แสดงรายการ “Discover flexible job opportunities”
- แสดงรายการ “Apply or hire with confidence”
- แสดงรายการ “Keep your next steps organized”
- แสดงข้อความ “More ways to work, one place to start.”
- แสดงประเภทงาน “Part-time · Fixed-term · Project-based”

**ส่วนขวา — Registration form**

- แสดง label “GET STARTED”
- แสดงหัวข้อ “Create your account”
- แสดงข้อความ “Choose your role and join JobFinder.”
- แสดง label “I’m joining as”
- แสดง registration form ตามลำดับที่กำหนด

## Scenario 3: เลือก Role

**Given** ผู้ใช้อยู่ใน registration form

**When** ผู้ใช้เลือก Role

**Then** ระบบต้องมี Role ให้เลือก 2 บทบาท ได้แก่ “Job seeker” และ “Employer”

**And** ผู้ใช้ต้องเลือกได้เพียง 1 Role

**And** Role ที่ถูกเลือกต้องแสดง selected state ตาม UI Design

**And** Role ที่ไม่ได้เลือกต้องแสดง unselected state

**And** ระบบต้องไม่อนุญาตให้ submit หากยังไม่ได้เลือก Role

**And** ค่าเริ่มต้นต้องเป็นไปตาม Role ที่ส่งมาจากหน้า Landing หากมี

## Scenario 4: กรอก Username

**Given** ผู้ใช้อยู่ใน registration form

**When** ผู้ใช้กรอก Username

**Then** ระบบต้องแสดง field label “Username”

**And** ต้องแสดง placeholder “Choose a username”

**And** Username ต้องเป็น mandatory field

**And** Username ต้องไม่ซ้ำกับบัญชีที่มีอยู่ในระบบ

## Scenario 5: กรอก Email

**Given** ผู้ใช้อยู่ใน registration form

**When** ผู้ใช้กรอก Email address

**Then** ระบบต้องแสดง field label “Email address”

**And** ต้องแสดง placeholder “Enter your email address”

**And** Email ต้องเป็น mandatory field

**And** ระบบต้องตรวจสอบรูปแบบ Email

**And** Email ต้องไม่ซ้ำกับบัญชีที่มีอยู่ในระบบ

## Scenario 6: กรอก Password

**Given** ผู้ใช้อยู่ใน registration form

**When** ผู้ใช้กรอก Password

**Then** ระบบต้องแสดง field label “Password”

**And** ต้องแสดง placeholder “Create a password”

**And** Password ต้องเป็น mandatory field

**And** Password ต้องถูกซ่อนเป็น password type โดยค่าเริ่มต้น

**And** ระบบต้องไม่แสดง Password แบบ plain text โดยค่าเริ่มต้น

## Scenario 7: แสดงหรือซ่อน Password

**Given** ผู้ใช้กรอก Password หรือ Confirm password

**When** ผู้ใช้กดปุ่ม “Show” หรือไอคอนรูปตา

**Then** ระบบต้องเปลี่ยน field เป็น text type และแสดง Password

**When** ผู้ใช้กดปุ่มเดิมอีกครั้ง

**Then** ระบบต้องซ่อน Password กลับเป็น password type

**And** ค่าที่กรอกต้องไม่สูญหาย

## Scenario 8: ยืนยัน Password

**Given** ผู้ใช้อยู่ใน registration form

**When** ผู้ใช้กรอก Confirm password

**Then** ระบบต้องแสดง field label “Confirm password”

**And** ต้องแสดง placeholder “Re-enter your password”

**And** Confirm password ต้องเป็น mandatory field

**And** Password และ Confirm password ต้องตรงกันก่อนอนุญาตให้ Register

## Scenario 9: Validation ของ Form

**Given** ผู้ใช้กรอกข้อมูลไม่ครบหรือไม่ถูกต้อง

**When** field กลายเป็น dirty หรือผู้ใช้กด Register

**Then** ระบบต้องแสดง inline error ใต้ field ที่เกี่ยวข้อง

**And** ต้องแสดง error กรณี Role ไม่ถูกเลือก, field ว่าง, Email ไม่ถูกต้อง, Username/Email ซ้ำ หรือ Password ไม่ตรงกัน

**And** ปุ่ม Register ต้องไม่ส่งคำขอจนกว่าข้อมูลทุก field จะถูกต้อง

## Scenario 10: ปุ่ม Register

**Given** ผู้ใช้ยังกรอกข้อมูลไม่ครบหรือข้อมูลไม่ถูกต้อง

**When** หน้า Register แสดงผล

**Then** ปุ่ม “Register” ต้อง disabled

**Given** ผู้ใช้เลือก Role และกรอก Username, Email, Password และ Confirm password ถูกต้องครบถ้วน

**When** form validation สำเร็จ

**Then** ปุ่ม “Register” ต้อง enabled

**Given** ผู้ใช้กดปุ่ม “Register”

**When** ระบบกำลังส่งคำขอ

**Then** ระบบต้องแสดง loading state

**And** ต้อง disable ปุ่มเพื่อป้องกันการ submit ซ้ำ

## Scenario 11: Register สำเร็จ

**Given** ผู้ใช้กรอกข้อมูลถูกต้องและบัญชียังไม่ซ้ำ

**When** ระบบสร้างบัญชีสำเร็จ

**Then** ระบบต้องแสดงข้อความยืนยันการสมัคร

**And** ระบบต้องนำผู้ใช้ไปยัง `/login`

**And** Role ที่สมัครต้องถูกใช้ในการ Login ครั้งต่อไป

## Scenario 12: Register ไม่สำเร็จ

**Given** Username หรือ Email มีอยู่ในระบบ หรือ API ทำงานล้มเหลว

**When** ผู้ใช้กด Register

**Then** ระบบต้องไม่สร้างบัญชีซ้ำ

**And** ระบบต้องแสดง error message ที่เข้าใจได้

**And** ต้องคงข้อมูลที่ไม่ใช่ข้อมูลลับไว้ให้ผู้ใช้แก้ไขได้

**And** ต้องไม่แสดง Password ใน error message หรือ log

## Scenario 13: Register ด้วย Google

**Given** ปุ่ม “Sign up with Google” พร้อมใช้งาน

**When** ผู้ใช้กดปุ่ม

**Then** ระบบต้องเริ่มกระบวนการสมัครผ่าน Google

**And** ต้องใช้ Role ที่ผู้ใช้เลือก

**And** เมื่อสำเร็จต้องสร้างบัญชีหรือผูกกับบัญชีเดิมตามกติกาของระบบ

**And** ต้องบันทึกว่าเป็นการสมัครผ่าน Google

**When** ผู้ใช้ยกเลิกหรือ Google signup ล้มเหลว

**Then** ระบบต้องแสดงข้อความแจ้งเตือนและให้ผู้ใช้ลองใหม่ได้

## Scenario 14: ไปหน้า Login

**Given** ผู้ใช้มีบัญชีอยู่แล้ว

**When** ผู้ใช้กดลิงก์ “Log in”

**Then** ระบบต้องนำผู้ใช้ไปยัง `/login`

## Scenario 15: Automation Testability

**Given** หน้า Register ต้องรองรับการทดสอบอัตโนมัติ

**When** QA เรียกใช้งาน element ที่โต้ตอบได้หรือจำเป็นต่อการทดสอบ

**Then** ทุก element ดังกล่าวต้องมี `data-testid` ที่ไม่ซ้ำกัน

**And** ค่า `data-testid` ต้องสื่อความหมาย คงที่ และไม่ซ้ำกันภายในหน้าเดียวกัน

**And** ต้องครอบคลุมอย่างน้อย Logo, Role selector, input ทุกช่อง, password toggle, Register button, Google button, Login link, validation message, loading state, error state และ section หลัก

## Scenario 16: API Specification

**Given** ระบบต้องส่งข้อมูลการสมัครไปยัง Backend

**When** ผู้ใช้สมัครด้วย Web form

**Then** ระบบต้องเรียก `POST /api/v1.0/register`

**And** Request body ต้องประกอบด้วย Role, Username, Email, Password และ Confirm password ตามที่ API กำหนด

**When** ผู้ใช้สมัครด้วย Google

**Then** Endpoint ต้องอยู่ภายใต้ `/api/v1.0/`

**And** API ต้องตอบกลับด้วย session/token หรือ error response ที่ชัดเจน

**And** API ต้องใช้ HTTP status code และ JSON response format ที่สอดคล้องกัน

## Scenario 17: Database Specification

**Given** ระบบได้รับข้อมูลการสมัครที่ผ่าน validation

**When** ระบบสร้างบัญชีใหม่

**Then** ระบบต้องสร้าง `userid` เป็น UUID ที่ไม่ซ้ำกัน

**And** `username` และ Email ต้องไม่ซ้ำกันใน Database

**And** Password ต้องจัดเก็บเป็น password hash เท่านั้น

**And** ต้องบันทึก Role ของผู้ใช้เพื่อใช้ตรวจสอบสิทธิ์ตอน Login

**And** `use_status` ต้องกำหนดเป็น `1` สำหรับบัญชีที่ใช้งานได้

**And** `is_register_with_google` ต้องเป็น `0` สำหรับ Web registration และ `1` สำหรับ Google registration

**And** การสร้างข้อมูลผู้ใช้ต้องทำเป็น transaction

**And** หากบันทึกข้อมูลไม่สำเร็จต้องไม่สร้างบัญชีบางส่วน

**And** ต้องไม่บันทึก Password, Google token หรือข้อมูลลับลงใน log

| **column name** | **Type** | **What to contain** |
| --- | --- | --- |
| userid | UUID | unique UUID |
| username | varchar (20) | username |
| password | varchar (20) | hash password |
| use\_status | Boolean | 1: in use 0: not in use |
| is\_register\_with\_google | Boolean | 1: Register via google 0: Register via web base |
| th\_name | varchar (20) | username in thai |
| th\_lastName | varchar (20) | user last name in thai |
| en\_name | varchar (20) | username in english |
| en\_lastName | varchar (20) | user last name in english |
| resume\_key | varchar (50) | resume R2 key |
| profile\_photo\_key | varchar (50) | profile picture R2 Key |
| summary\_personal\_description | text | summary personal description |
| working\_history | JSON | working history in json format |
| education\_history | JSON | education history in json format |
| certificate | JSON | cerificate in json format |
| skills | JSON | skill in json format |
| language | JSON | language in json format |
| about\_your\_next\_role | JSON | about your next role in json format |

## Post-Registration Redirect

**Given** ผู้ใช้กรอกข้อมูล Register ถูกต้องและระบบสร้างบัญชีสำเร็จ  

**When** การ Register เสร็จสิ้นใน Sprint ปัจจุบัน  

**Then** ระบบต้อง redirect ผู้ใช้ไปยัง `/login`

**หมายเหตุสำหรับอนาคต:**  

หลังจากมีหน้า Profile Creation แล้ว ระบบจะเปลี่ยน redirect หลัง Register สำเร็จจาก `/login` ไปยังหน้า Profile Creation

---

# Forgot Password

# Forgot Password

**Sprint:** 1 - Setup and Authorization

**Design-Reference:** [Figma Design](https://www.figma.com/design/3S0Es1W5bACmqbZnx5CnsE/JobFinderProject?node-id=14-927&p=f&t=X7US06QKkxu7Ovkq-0)

## Universal Acceptance Criteria

## Scenario 1: เปิดหน้า Forgot Password

**Given** ผู้ใช้ต้องการกู้คืนบัญชี  

**When** ผู้ใช้เปิด endpoint `/forgotPassword`  

**Then** ระบบต้องแสดงหน้า “Forgot your password?” ตาม UI Design  

**And** ต้องแสดงข้อความ “ACCOUNT RECOVERY”  

**And** ต้องแสดงข้อความอธิบายว่าให้กรอก Email เพื่อรับลิงก์รีเซ็ตรหัสผ่าน  

**And** ต้องแสดง Brand/Marketing panel ตาม UI Design

## Scenario 2: แสดง Email field

**Given** ผู้ใช้อยู่ที่หน้า Forgot Password  

**When** หน้าโหลดเสร็จ  

**Then** ระบบต้องแสดง label “Email address”  

**And** ต้องแสดง placeholder “Enter your email address”  

**And** Email ต้องเป็น mandatory field  

**And** ระบบต้องรับ Email ที่ผู้ใช้ลงทะเบียนไว้

## Scenario 3: ตรวจสอบ Email

**Given** ผู้ใช้กรอก Email  

**When** Email ว่างหรือรูปแบบไม่ถูกต้อง  

**Then** ระบบต้องแสดง inline error ใต้ Email field  

**And** ต้องไม่ส่งคำขอไปยัง Backend  

**And** ปุ่ม “Send reset link” ต้อง disabled จนกว่า Email จะถูกต้อง

## Scenario 4: ส่งคำขอ Reset Password

**Given** ผู้ใช้กรอก Email ที่มีรูปแบบถูกต้อง  

**When** ผู้ใช้กดปุ่ม “Send reset link”  

**Then** ระบบต้องแสดง loading state  

**And** ต้อง disable ปุ่มเพื่อป้องกันการส่งคำขอซ้ำ  

**And** ระบบต้องส่งคำขอไปยัง Forgot Password API

## Scenario 5: ส่งลิงก์ผ่าน Email สำเร็จ

**Given** Email มีอยู่ในระบบและ API ทำงานสำเร็จ  

**When** ระบบสร้างคำขอ Forgot Password  

**Then** ระบบต้องสร้างลิงก์สำหรับตั้งรหัสผ่านใหม่  

**And** ระบบต้องส่งลิงก์ Forgot Password ไปยัง Email ของผู้ใช้  

**And** ลิงก์ต้องนำผู้ใช้ไปยังหน้า Create New Password  

**And** ลิงก์ต้องมี token ที่ปลอดภัย มีอายุจำกัด และใช้ได้เพียงครั้งเดียว  

**And** ระบบต้องแสดงข้อความแจ้งว่าส่งลิงก์ Reset Password แล้ว

## Scenario 6: Email ไม่มีบัญชีในระบบ

**Given** Email ที่ผู้ใช้กรอกไม่มีอยู่ในระบบ  

**When** ผู้ใช้กด “Send reset link”  

**Then** ระบบต้องแสดงข้อความทั่วไปที่ไม่เปิดเผยว่า Email มีบัญชีอยู่หรือไม่  

**And** ระบบต้องไม่เปิดเผยข้อมูลบัญชีเพื่อป้องกัน Account Enumeration  

**And** ระบบต้องไม่ส่งลิงก์ไปยัง Email ที่ไม่มีบัญชี

## Scenario 7: API หรือ Email service ล้มเหลว

**Given** Forgot Password API หรือ Email service ทำงานล้มเหลว  

**When** ผู้ใช้กด “Send reset link”  

**Then** ระบบต้องแสดง error message ที่เข้าใจได้  

**And** ต้องไม่แสดงสถานะว่าส่งลิงก์สำเร็จ  

**And** ผู้ใช้ต้องสามารถลองส่งคำขอใหม่ได้

## Scenario 8: กลับไปหน้า Login

**Given** ผู้ใช้อยู่ที่หน้า Forgot Password  

**When** ผู้ใช้กด “Back to log in”  

**Then** ระบบต้องนำผู้ใช้ไปยัง endpoint `/login`

## Scenario 9: Automation Testability

**Given** หน้า Forgot Password ต้องรองรับการทดสอบอัตโนมัติ  

**When** QA เรียกใช้งาน element ที่โต้ตอบได้หรือจำเป็นต่อการทดสอบ  

**Then** ทุก element ดังกล่าวต้องมี `data-testid` ที่ไม่ซ้ำกัน  

**And** ค่า `data-testid` ต้องสื่อความหมาย คงที่ และไม่ซ้ำกันภายในหน้าเดียวกัน  

**And** ต้องครอบคลุม Logo, Email input, Send reset link button, Back to log in link, validation message, loading state, success message, error message และ section หลัก

## Scenario 10: API Specification

**Given** ผู้ใช้ส่งคำขอ Forgot Password  

**When** ระบบเรียกใช้ Backend  

**Then** ระบบต้องใช้ `POST /api/v1.0/forgot-password`  

**And** Request body ต้องประกอบด้วย Email  

**And** API ต้องส่ง Response เป็น JSON format ที่สอดคล้องกัน  

**And** API ต้องใช้ HTTP status code ที่เหมาะสม  

**And** API ต้องไม่ส่ง reset token กลับมาใน response ที่แสดงต่อผู้ใช้

### Scenario 11: Database Specification

**Given** Email ผ่านการตรวจสอบรูปแบบ  

**When** ระบบสร้างคำขอ Forgot Password  

**Then** ระบบต้องค้นหาบัญชีจาก Email  

**And** ต้องสร้าง reset token ที่สุ่มและปลอดภัย  

**And** ต้องจัดเก็บ token ในรูปแบบ hash  

**And** ต้องกำหนดวันหมดอายุของ token  

**And** token ต้องเชื่อมโยงกับบัญชีผู้ใช้  

**And** token ต้องใช้ได้เพียงครั้งเดียว  

**And** หากสร้างหรือบันทึก token ไม่สำเร็จ ระบบต้องไม่แสดงว่าส่ง Email สำเร็จ  

**And** ระบบต้องไม่บันทึก token แบบ plain text หรือข้อมูลลับลงใน log

---

# Create New Password

# Create New Password

**Sprint:** 1 - Setup and Authorization

**Design-Reference:** [Figma Design](https://www.figma.com/design/3S0Es1W5bACmqbZnx5CnsE/JobFinderProject?node-id=14-927&p=f&t=X7US06QKkxu7Ovkq-0)

## Universal Acceptance Criteria

## Scenario 1: เปิดหน้า Create New Password

**Given** ผู้ใช้ได้รับ Forgot Password link ผ่าน Email  

**When** ผู้ใช้เปิดลิงก์ที่มี reset token  

**Then** ระบบต้องแสดงหน้า “Create a new password”  

**And** ต้องแสดงข้อความ “ACCOUNT RECOVERY”  

**And** ต้องแสดงข้อความแนะนำให้สร้าง Password ใหม่  

**And** ต้องแสดง Brand/Marketing panel ตาม UI Design

## Scenario 2: แสดง New password field

**Given** ผู้ใช้อยู่ที่หน้า Create New Password  

**When** หน้าโหลดเสร็จ  

**Then** ระบบต้องแสดง label “New password”  

**And** ต้องแสดง placeholder “Enter your new password”  

**And** New password ต้องเป็น mandatory field  

**And** input ต้องแสดงเป็น password type โดยค่าเริ่มต้น

## Scenario 3: แสดง Confirm new password field

**Given** ผู้ใช้อยู่ที่หน้า Create New Password  

**When** หน้าโหลดเสร็จ  

**Then** ระบบต้องแสดง label “Confirm new password”  

**And** ต้องแสดง placeholder “Re-enter your new password”  

**And** Confirm new password ต้องเป็น mandatory field  

**And** input ต้องแสดงเป็น password type โดยค่าเริ่มต้น

## Scenario 4: แสดงหรือซ่อน Password

**Given** ผู้ใช้กรอก New password หรือ Confirm new password  

**When** ผู้ใช้กด “Show” ของ field ใด field หนึ่ง  

**Then** ระบบต้องเปลี่ยน field นั้นเป็น text type และแสดง Password  

**When** ผู้ใช้กด “Show” อีกครั้ง  

**Then** ระบบต้องซ่อน Password กลับเป็น password type  

**And** ค่าที่กรอกต้องไม่สูญหาย  

**And** การแสดงหรือซ่อน Password ของ field หนึ่งต้องไม่เปลี่ยนอีก field หนึ่ง

## Scenario 5: ตรวจสอบ Password

**Given** ผู้ใช้กรอก New password และ Confirm new password  

**When** field กลายเป็น dirty หรือผู้ใช้กด Reset password  

**Then** ระบบต้องแสดง inline error หาก field ใดว่าง  

**And** ระบบต้องตรวจสอบ Password policy  

**And** ระบบต้องตรวจสอบว่า New password และ Confirm new password ตรงกัน  

**And** ระบบต้องไม่ส่งคำขอหาก Password ไม่ผ่าน validation

## Scenario 6: ปุ่ม Reset password

**Given** New password หรือ Confirm new password ยังไม่ครบหรือไม่ถูกต้อง  

**When** หน้า Create New Password แสดงผล  

**Then** ปุ่ม “Reset password” ต้อง disabled

**Given** ผู้ใช้กรอกข้อมูลครบและผ่าน validation  

**When** form validation สำเร็จ  

**Then** ปุ่ม “Reset password” ต้อง enabled

**Given** ผู้ใช้กดปุ่ม “Reset password”  

**When** ระบบกำลังส่งคำขอ  

**Then** ระบบต้องแสดง loading state  

**And** ต้อง disable ปุ่มเพื่อป้องกันการ submit ซ้ำ

## Scenario 7: Reset Password สำเร็จ

**Given** reset token ถูกต้อง ยังไม่หมดอายุ และยังไม่ถูกใช้งาน  

**And** New password และ Confirm new password ตรงกัน  

**When** ผู้ใช้กด “Reset password”  

**Then** ระบบต้องเปลี่ยน Password สำเร็จ  

**And** ต้องทำให้ reset token ไม่สามารถใช้งานซ้ำได้  

**And** ต้องแสดงข้อความยืนยัน  

**And** ระบบต้องนำผู้ใช้ไปยัง `/login`

## Scenario 8: Reset token ไม่ถูกต้อง

**Given** reset token ไม่ถูกต้อง หมดอายุ หรือถูกใช้ไปแล้ว  

**When** ผู้ใช้เปิดลิงก์หรือกด “Reset password”  

**Then** ระบบต้องไม่เปลี่ยน Password  

**And** ต้องแสดง error message ที่เข้าใจได้  

**And** ต้องไม่แสดง Password หรือ token ใน error message  

**And** ผู้ใช้ต้องสามารถกลับไปยัง `/login` หรือขอ Forgot Password ใหม่ได้

## Scenario 9: Reset Password API ล้มเหลว

**Given** Reset Password API หรือ Database ทำงานล้มเหลว  

**When** ผู้ใช้ส่งคำขอ Reset Password  

**Then** ระบบต้องแสดง error message  

**And** ต้องไม่แสดงสถานะว่าสำเร็จ  

**And** ต้องไม่ทำให้ Password เปลี่ยนบางส่วน  

**And** ผู้ใช้ต้องสามารถลองใหม่ได้เมื่อเหมาะสม

## Scenario 10: กลับไปหน้า Login

**Given** ผู้ใช้อยู่ที่หน้า Create New Password  

**When** ผู้ใช้กด “Back to log in”  

**Then** ระบบต้องนำผู้ใช้ไปยัง endpoint `/login`

## Scenario 11: Automation Testability

**Given** หน้า Create New Password ต้องรองรับการทดสอบอัตโนมัติ  

**When** QA เรียกใช้งาน element ที่โต้ตอบได้หรือจำเป็นต่อการทดสอบ  

**Then** ทุก element ดังกล่าวต้องมี `data-testid` ที่ไม่ซ้ำกัน  

**And** ค่า `data-testid` ต้องสื่อความหมาย คงที่ และไม่ซ้ำกันภายในหน้าเดียวกัน  

**And** ต้องครอบคลุม Logo, New password input, Confirm new password input, password toggle ทุกตัว, Reset password button, Back to log in link, validation message, loading state, success message, error message และ section หลัก

## Scenario 12: API Specification

**Given** ผู้ใช้ส่งคำขอเปลี่ยน Password  

**When** ระบบเรียกใช้ Backend  

**Then** ระบบต้องใช้ `POST /api/v1.0/reset-password`  

**And** Request body ต้องประกอบด้วย reset token, new password และ confirm password  

**And** API ต้องตรวจสอบ token ก่อนเปลี่ยน Password  

**And** API ต้องส่ง JSON response format ที่สอดคล้องกัน  

**And** API ต้องใช้ HTTP status code ที่เหมาะสม  

**And** API ต้องไม่ส่ง Password หรือ token กลับมาใน response

## Scenario 13: Database Specification

**Given** ระบบได้รับคำขอ Reset Password  

**When** ระบบตรวจสอบ reset token  

**Then** ระบบต้องตรวจสอบว่า token ถูกต้อง ยังไม่หมดอายุ และยังไม่ถูกใช้งาน  

**And** ระบบต้องบันทึก Password ใหม่ในรูปแบบ password hash เท่านั้น  

**And** เมื่อเปลี่ยน Password สำเร็จ ระบบต้องทำให้ token ไม่สามารถใช้ซ้ำได้  

**And** การเปลี่ยน Password และการยกเลิก token ต้องสำเร็จภายใน transaction เดียวกัน  

**And** หาก token ไม่ถูกต้องหรือ Database ทำงานล้มเหลว ระบบต้องไม่แก้ไข Password  

**And** ระบบต้องไม่บันทึก Password, reset token หรือข้อมูลลับลงใน log


