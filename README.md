
```
assignment
├─ .ai
│  ├─ challenge.md
│  └─ rules.md
├─ backend
│  ├─ .env
│  ├─ .env.example
│  ├─ .idea
│  │  ├─ misc.xml
│  │  ├─ modules.xml
│  │  ├─ school-mgmt-backend.iml
│  │  └─ vcs.xml
│  ├─ README.md
│  ├─ package-lock.json
│  ├─ package.json
│  ├─ public
│  │  ├─ academics.svg
│  │  ├─ accountSetting.svg
│  │  ├─ annualLeave.svg
│  │  ├─ communication.svg
│  │  ├─ dashboard.svg
│  │  ├─ familyLeave.svg
│  │  ├─ hr.svg
│  │  ├─ leave.svg
│  │  ├─ rolesAndPermissions.svg
│  │  ├─ sickLeave.svg
│  │  ├─ staff.svg
│  │  ├─ students.svg
│  │  ├─ studyLeave.svg
│  │  └─ systemSetting.svg
│  └─ src
│     ├─ app.js
│     ├─ config
│     │  ├─ cors.js
│     │  ├─ db.js
│     │  ├─ env.js
│     │  └─ index.js
│     ├─ constants
│     │  ├─ error-messages.js
│     │  └─ index.js
│     ├─ cookie.js
│     ├─ middlewares
│     │  ├─ authenticate-token.js
│     │  ├─ check-api-access.js
│     │  ├─ csrf-protection.js
│     │  ├─ handle-404-error.js
│     │  ├─ handle-email-verification-token.js
│     │  ├─ handle-global-error.js
│     │  ├─ handle-password-setup-token.js
│     │  ├─ index.js
│     │  └─ is-user-admin.js
│     ├─ modules
│     │  ├─ access-control
│     │  │  ├─ access-control-controller.js
│     │  │  ├─ access-control-repository.js
│     │  │  ├─ access-control-router.js
│     │  │  └─ access-control-service.js
│     │  ├─ account
│     │  │  ├─ account-controller.js
│     │  │  ├─ account-repository.js
│     │  │  ├─ account-router.js
│     │  │  └─ account-service.js
│     │  ├─ auth
│     │  │  ├─ auth-controller.js
│     │  │  ├─ auth-repository.js
│     │  │  ├─ auth-router.js
│     │  │  ├─ auth-schema.js
│     │  │  └─ auth-service.js
│     │  ├─ class-teacher
│     │  │  ├─ class-teacher-controller.js
│     │  │  ├─ class-teacher-repository.js
│     │  │  ├─ class-teacher-router.js
│     │  │  └─ class-teacher-service.js
│     │  ├─ classes
│     │  │  ├─ classes-controller.js
│     │  │  ├─ classes-repository.js
│     │  │  ├─ classes-router.js
│     │  │  └─ classes-service.js
│     │  ├─ dashboard
│     │  │  ├─ dashboard-controller.js
│     │  │  ├─ dashboard-repository.js
│     │  │  └─ dashboard-service.js
│     │  ├─ departments
│     │  │  ├─ department-controller.js
│     │  │  ├─ department-module.js
│     │  │  ├─ department-repository.js
│     │  │  ├─ department-router.js
│     │  │  └─ department-service.js
│     │  ├─ leave
│     │  │  ├─ leave-controller.js
│     │  │  ├─ leave-repository.js
│     │  │  ├─ leave-router.js
│     │  │  └─ leave-service.js
│     │  ├─ notices
│     │  │  ├─ notices-controller.js
│     │  │  ├─ notices-repository.js
│     │  │  ├─ notices-router.js
│     │  │  └─ notices-service.js
│     │  ├─ roles-and-permissions
│     │  │  ├─ rp-controller.js
│     │  │  ├─ rp-repository.js
│     │  │  ├─ rp-router.js
│     │  │  └─ rp-service.js
│     │  ├─ sections
│     │  │  ├─ section-controller.js
│     │  │  ├─ section-repository.js
│     │  │  ├─ section-router.js
│     │  │  └─ section-service.js
│     │  ├─ staffs
│     │  │  ├─ staffs-controller.js
│     │  │  ├─ staffs-repository.js
│     │  │  ├─ staffs-router.js
│     │  │  └─ staffs-service.js
│     │  └─ students
│     │     ├─ students-controller.js
│     │     ├─ students-repository.js
│     │     ├─ students-service.js
│     │     └─ sudents-router.js
│     ├─ routes
│     │  └─ v1.js
│     ├─ scripts
│     │  └─ seed-db.js
│     ├─ server.js
│     ├─ shared
│     │  └─ repository
│     │     ├─ find-user-by-id.js
│     │     ├─ index.js
│     │     └─ insert-refresh-token.js
│     ├─ templates
│     │  ├─ email-verification-template.js
│     │  ├─ index.js
│     │  └─ pwd-setup-template.js
│     └─ utils
│        ├─ api-error.js
│        ├─ apiErrorHandler.js
│        ├─ asyncErrorHandler.js
│        ├─ check-notice-permission.js
│        ├─ csrf-handle.js
│        ├─ format-my-permission.js
│        ├─ get-access-item-hierarchy.js
│        ├─ handle-password.js
│        ├─ index.js
│        ├─ is-object-empty.js
│        ├─ jwt-handle.js
│        ├─ process-db-request.js
│        ├─ send-account-verification-email.js
│        ├─ send-email.js
│        ├─ send-password-setup-email.js
│        └─ validate-request.js
├─ frontend
│  ├─ .env
│  ├─ .env.example
│  ├─ .eslintignore
│  ├─ .eslintrc.cjs
│  ├─ .husky
│  │  └─ pre-commit
│  ├─ .prettierignore
│  ├─ .prettierrc.json
│  ├─ Caddyfile
│  ├─ README.md
│  ├─ index.html
│  ├─ nixpacks.toml
│  ├─ package-lock.json
│  ├─ package.json
│  ├─ src
│  │  ├─ api
│  │  │  ├─ api.ts
│  │  │  ├─ index.ts
│  │  │  └─ tag-types.ts
│  │  ├─ app.tsx
│  │  ├─ assets
│  │  │  └─ style.css
│  │  ├─ components
│  │  │  ├─ dialog-modal
│  │  │  │  ├─ dialog-modal.tsx
│  │  │  │  └─ index.ts
│  │  │  ├─ errors
│  │  │  │  ├─ api-error.tsx
│  │  │  │  ├─ error-page.tsx
│  │  │  │  ├─ index.ts
│  │  │  │  └─ not-found.tsx
│  │  │  ├─ layout
│  │  │  │  ├─ app-bar-layout.tsx
│  │  │  │  ├─ drawer-content.tsx
│  │  │  │  ├─ index.ts
│  │  │  │  ├─ main-layout.tsx
│  │  │  │  └─ permission-error-layout.tsx
│  │  │  ├─ page-content-header
│  │  │  │  ├─ header.tsx
│  │  │  │  └─ index.ts
│  │  │  ├─ tab-panel
│  │  │  │  ├─ index.ts
│  │  │  │  └─ tab-panel.tsx
│  │  │  ├─ table-row-with-col-span
│  │  │  │  ├─ index.ts
│  │  │  │  └─ table-row.tsx
│  │  │  ├─ user-account-basic
│  │  │  │  ├─ index.tsx
│  │  │  │  ├─ user-account-basic-type.ts
│  │  │  │  └─ user-account-basic.tsx
│  │  │  └─ user-account-profile
│  │  │     ├─ index.ts
│  │  │     ├─ staff-profile.tsx
│  │  │     └─ student-profile.tsx
│  │  ├─ constants.ts
│  │  ├─ domains
│  │  │  ├─ account
│  │  │  │  ├─ components
│  │  │  │  │  ├─ change-password.tsx
│  │  │  │  │  └─ index.ts
│  │  │  │  └─ pages
│  │  │  │     ├─ account-page.tsx
│  │  │  │     └─ index.ts
│  │  │  ├─ auth
│  │  │  │  ├─ api
│  │  │  │  │  ├─ auth-api.ts
│  │  │  │  │  └─ index.ts
│  │  │  │  ├─ pages
│  │  │  │  │  ├─ index.ts
│  │  │  │  │  ├─ login
│  │  │  │  │  │  ├─ login-form.tsx
│  │  │  │  │  │  └─ login-page.tsx
│  │  │  │  │  └─ setup-password
│  │  │  │  │     ├─ setup-password-form.tsx
│  │  │  │  │     └─ setup-password-page.tsx
│  │  │  │  ├─ slice
│  │  │  │  │  ├─ auth-slice.ts
│  │  │  │  │  └─ index.ts
│  │  │  │  └─ types
│  │  │  │     ├─ auth-schema.ts
│  │  │  │     ├─ auth-type.ts
│  │  │  │     └─ index.ts
│  │  │  ├─ class
│  │  │  │  ├─ api
│  │  │  │  │  ├─ class-api.ts
│  │  │  │  │  └─ index.ts
│  │  │  │  ├─ components
│  │  │  │  │  ├─ index.ts
│  │  │  │  │  └─ manage-class.tsx
│  │  │  │  ├─ pages
│  │  │  │  │  ├─ edit-class-page.tsx
│  │  │  │  │  ├─ index.ts
│  │  │  │  │  └─ list
│  │  │  │  │     ├─ class-data.tsx
│  │  │  │  │     ├─ delete-class.tsx
│  │  │  │  │     └─ list-class-page.tsx
│  │  │  │  └─ types
│  │  │  │     ├─ class-schema.ts
│  │  │  │     ├─ class-type.ts
│  │  │  │     └─ index.ts
│  │  │  ├─ class-teacher
│  │  │  │  ├─ api
│  │  │  │  │  ├─ class-teacher-api.ts
│  │  │  │  │  └─ index.ts
│  │  │  │  ├─ components
│  │  │  │  │  ├─ index.ts
│  │  │  │  │  └─ manage-class-teacher.tsx
│  │  │  │  └─ pages
│  │  │  │     ├─ edit-class-teacher-page.tsx
│  │  │  │     ├─ index.ts
│  │  │  │     └─ list
│  │  │  │        ├─ class-teacher-data.tsx
│  │  │  │        └─ list-class-teachers-page.tsx
│  │  │  ├─ dashboard
│  │  │  │  ├─ api
│  │  │  │  │  ├─ dashboard-api.ts
│  │  │  │  │  └─ index.ts
│  │  │  │  ├─ components
│  │  │  │  │  ├─ celebrations.tsx
│  │  │  │  │  ├─ grid-card.tsx
│  │  │  │  │  ├─ index.ts
│  │  │  │  │  ├─ leave-policy-detail.tsx
│  │  │  │  │  ├─ notices.tsx
│  │  │  │  │  └─ who-is-out.tsx
│  │  │  │  ├─ pages
│  │  │  │  │  ├─ dashboard-page.tsx
│  │  │  │  │  └─ index.ts
│  │  │  │  ├─ types
│  │  │  │  │  ├─ dashboard-type.ts
│  │  │  │  │  └─ index.ts
│  │  │  │  └─ util
│  │  │  │     ├─ get-celebration-date.ts
│  │  │  │     ├─ get-who-is-out-date.ts
│  │  │  │     └─ index.ts
│  │  │  ├─ department
│  │  │  │  ├─ api
│  │  │  │  │  ├─ department-api.ts
│  │  │  │  │  └─ index.ts
│  │  │  │  ├─ components
│  │  │  │  │  ├─ index.ts
│  │  │  │  │  └─ manage-department.tsx
│  │  │  │  ├─ pages
│  │  │  │  │  ├─ edit-department-page.tsx
│  │  │  │  │  ├─ index.ts
│  │  │  │  │  └─ list
│  │  │  │  │     ├─ delete-department.tsx
│  │  │  │  │     ├─ department-data.tsx
│  │  │  │  │     └─ list-departments-page.tsx
│  │  │  │  └─ types
│  │  │  │     ├─ department-schema.ts
│  │  │  │     ├─ department-types.ts
│  │  │  │     └─ index.ts
│  │  │  ├─ leave
│  │  │  │  ├─ api
│  │  │  │  │  ├─ index.ts
│  │  │  │  │  └─ leave-api.ts
│  │  │  │  ├─ components
│  │  │  │  │  ├─ index.ts
│  │  │  │  │  ├─ leave-detail.tsx
│  │  │  │  │  ├─ leave-form.tsx
│  │  │  │  │  ├─ leave-policy-detail.tsx
│  │  │  │  │  ├─ leave-status.tsx
│  │  │  │  │  └─ request-history-table.tsx
│  │  │  │  ├─ pages
│  │  │  │  │  ├─ define
│  │  │  │  │  │  ├─ components
│  │  │  │  │  │  │  ├─ add-edit-policy.tsx
│  │  │  │  │  │  │  ├─ add-people-to-policy.tsx
│  │  │  │  │  │  │  ├─ overview-tab
│  │  │  │  │  │  │  │  ├─ add-policy.tsx
│  │  │  │  │  │  │  │  ├─ list-policy.tsx
│  │  │  │  │  │  │  │  └─ overview-tab.tsx
│  │  │  │  │  │  │  ├─ policy-status.tsx
│  │  │  │  │  │  │  └─ policy-tab
│  │  │  │  │  │  │     ├─ manage-policy.tsx
│  │  │  │  │  │  │     ├─ policy-tab.tsx
│  │  │  │  │  │  │     ├─ remove-user-from-policy.tsx
│  │  │  │  │  │  │     └─ user-list.tsx
│  │  │  │  │  │  ├─ context
│  │  │  │  │  │  │  ├─ leave-define-context.ts
│  │  │  │  │  │  │  └─ leave-define-provider.tsx
│  │  │  │  │  │  └─ leave-define-page.tsx
│  │  │  │  │  ├─ index.ts
│  │  │  │  │  ├─ pending
│  │  │  │  │  │  ├─ components
│  │  │  │  │  │  │  ├─ handle-leave-request.tsx
│  │  │  │  │  │  │  └─ pending-request.tsx
│  │  │  │  │  │  └─ leave-pending-page.tsx
│  │  │  │  │  └─ request
│  │  │  │  │     ├─ components
│  │  │  │  │     │  ├─ delete-leave-request.tsx
│  │  │  │  │     │  ├─ edit-leave-request.tsx
│  │  │  │  │     │  ├─ my-leave-policies.tsx
│  │  │  │  │     │  ├─ my-leave-request-history.tsx
│  │  │  │  │     │  └─ request-new-leave.tsx
│  │  │  │  │     ├─ context
│  │  │  │  │     │  ├─ leave-request-context.ts
│  │  │  │  │     │  └─ leave-request-provider.tsx
│  │  │  │  │     └─ my-leave-request-page.tsx
│  │  │  │  └─ types
│  │  │  │     ├─ index.ts
│  │  │  │     ├─ leave-schema.ts
│  │  │  │     └─ leave-type.ts
│  │  │  ├─ notice
│  │  │  │  ├─ api
│  │  │  │  │  ├─ index.ts
│  │  │  │  │  └─ notice-api.ts
│  │  │  │  ├─ components
│  │  │  │  │  ├─ delete-recipient.tsx
│  │  │  │  │  ├─ index.ts
│  │  │  │  │  ├─ manage-recipients.tsx
│  │  │  │  │  ├─ notice-data.tsx
│  │  │  │  │  ├─ notice-form.tsx
│  │  │  │  │  ├─ notice-status.tsx
│  │  │  │  │  └─ view-notice-skeleton.tsx
│  │  │  │  ├─ pages
│  │  │  │  │  ├─ add-notice-page.tsx
│  │  │  │  │  ├─ edit-notice-page.tsx
│  │  │  │  │  ├─ index.ts
│  │  │  │  │  ├─ list-notices-page.tsx
│  │  │  │  │  ├─ manage-notice-page.tsx
│  │  │  │  │  ├─ recipients
│  │  │  │  │  │  ├─ edit-notice-recipient-page.tsx
│  │  │  │  │  │  ├─ list-notice-recipients-page.tsx
│  │  │  │  │  │  └─ notice-recipients-data.tsx
│  │  │  │  │  └─ view-notice-page.tsx
│  │  │  │  ├─ reducer
│  │  │  │  │  ├─ index.ts
│  │  │  │  │  └─ notice-reducer.ts
│  │  │  │  └─ types
│  │  │  │     ├─ index.ts
│  │  │  │     ├─ notice-schema.ts
│  │  │  │     └─ notice-type.ts
│  │  │  ├─ role-and-permission
│  │  │  │  ├─ api
│  │  │  │  │  ├─ index.ts
│  │  │  │  │  └─ role-and-permission-api.ts
│  │  │  │  ├─ components
│  │  │  │  │  ├─ add-edit-role.tsx
│  │  │  │  │  ├─ handle-role-status.tsx
│  │  │  │  │  ├─ overview-tab
│  │  │  │  │  │  ├─ add-role.tsx
│  │  │  │  │  │  ├─ list-roles.tsx
│  │  │  │  │  │  └─ overview-tab.tsx
│  │  │  │  │  ├─ role-manage.tsx
│  │  │  │  │  └─ roles-tab
│  │  │  │  │     ├─ permissions-tab
│  │  │  │  │     │  ├─ add-edit-permission.tsx
│  │  │  │  │     │  ├─ delete-permission.tsx
│  │  │  │  │     │  ├─ permission-list.tsx
│  │  │  │  │     │  └─ permissions-tab.tsx
│  │  │  │  │     ├─ roles-tab.tsx
│  │  │  │  │     └─ users-tab
│  │  │  │  │        ├─ switch-user-role.tsx
│  │  │  │  │        ├─ user-list.tsx
│  │  │  │  │        └─ users-tab.tsx
│  │  │  │  ├─ context
│  │  │  │  │  ├─ role-permission-context.tsx
│  │  │  │  │  └─ role-permission-provider.tsx
│  │  │  │  ├─ pages
│  │  │  │  │  ├─ index.ts
│  │  │  │  │  └─ role-and-permission-page.tsx
│  │  │  │  └─ types
│  │  │  │     ├─ index.ts
│  │  │  │     ├─ rp-schema.ts
│  │  │  │     └─ rp-type.ts
│  │  │  ├─ section
│  │  │  │  ├─ api
│  │  │  │  │  ├─ index.ts
│  │  │  │  │  └─ section-api.ts
│  │  │  │  ├─ components
│  │  │  │  │  ├─ index.ts
│  │  │  │  │  └─ manage-section.tsx
│  │  │  │  ├─ pages
│  │  │  │  │  ├─ edit-section-page.tsx
│  │  │  │  │  ├─ index.ts
│  │  │  │  │  └─ list
│  │  │  │  │     ├─ delete-section.tsx
│  │  │  │  │     ├─ list-section-page.tsx
│  │  │  │  │     └─ section-data.tsx
│  │  │  │  └─ types
│  │  │  │     ├─ index.ts
│  │  │  │     ├─ section-schema.ts
│  │  │  │     └─ section-type.ts
│  │  │  ├─ staff
│  │  │  │  ├─ api
│  │  │  │  │  ├─ index.ts
│  │  │  │  │  └─ staff-api.ts
│  │  │  │  ├─ components
│  │  │  │  │  ├─ forms
│  │  │  │  │  │  ├─ adddress.tsx
│  │  │  │  │  │  ├─ basic-information.tsx
│  │  │  │  │  │  ├─ filter-staff.tsx
│  │  │  │  │  │  ├─ index.ts
│  │  │  │  │  │  ├─ other-information.tsx
│  │  │  │  │  │  ├─ parents-information.tsx
│  │  │  │  │  │  └─ staff-initial-state.ts
│  │  │  │  │  └─ views
│  │  │  │  │     ├─ index.ts
│  │  │  │  │     ├─ mini-avatar.tsx
│  │  │  │  │     ├─ others.tsx
│  │  │  │  │     ├─ parents-information.tsx
│  │  │  │  │     ├─ personal-detail.tsx
│  │  │  │  │     └─ staff-account-edit.tsx
│  │  │  │  ├─ hooks
│  │  │  │  │  ├─ index.ts
│  │  │  │  │  ├─ use-get-roles.ts
│  │  │  │  │  ├─ use-get-staff-detail.ts
│  │  │  │  │  └─ use-get-staffs.ts
│  │  │  │  ├─ pages
│  │  │  │  │  ├─ add-staff-page.tsx
│  │  │  │  │  ├─ edit-staff-page.tsx
│  │  │  │  │  ├─ index.ts
│  │  │  │  │  ├─ list-staffs-page.tsx
│  │  │  │  │  └─ view-staff-page.tsx
│  │  │  │  └─ types
│  │  │  │     ├─ index.ts
│  │  │  │     ├─ staff-schema.ts
│  │  │  │     └─ staff-type.ts
│  │  │  └─ student
│  │  │     ├─ api
│  │  │     │  ├─ index.ts
│  │  │     │  └─ student-api.ts
│  │  │     ├─ components
│  │  │     │  ├─ forms
│  │  │     │  │  ├─ academic-information.tsx
│  │  │     │  │  ├─ address-information.tsx
│  │  │     │  │  ├─ basic-information.tsx
│  │  │     │  │  ├─ filter-student.tsx
│  │  │     │  │  ├─ index.ts
│  │  │     │  │  ├─ other-information.tsx
│  │  │     │  │  └─ parents-and-guardian-information.tsx
│  │  │     │  └─ views
│  │  │     │     ├─ index.ts
│  │  │     │     ├─ mini-avatar.tsx
│  │  │     │     ├─ others.tsx
│  │  │     │     ├─ parents-and-guardian-information.tsx
│  │  │     │     ├─ personal-detail.tsx
│  │  │     │     └─ student-account-edit.tsx
│  │  │     ├─ hooks
│  │  │     │  ├─ index.ts
│  │  │     │  ├─ use-classes.ts
│  │  │     │  └─ use-get-student-detail.ts
│  │  │     ├─ pages
│  │  │     │  ├─ add-student-page.tsx
│  │  │     │  ├─ edit-student-page.tsx
│  │  │     │  ├─ index.ts
│  │  │     │  ├─ list-students-page.tsx
│  │  │     │  └─ view-student-page.tsx
│  │  │     ├─ reducer
│  │  │     │  ├─ index.ts
│  │  │     │  ├─ student-filter-reducer.ts
│  │  │     │  └─ student-form-reducer.ts
│  │  │     └─ types
│  │  │        ├─ index.ts
│  │  │        ├─ student-schema.ts
│  │  │        └─ student-type.ts
│  │  ├─ hooks
│  │  │  ├─ index.ts
│  │  │  ├─ use-handle-menu-action.ts
│  │  │  └─ use-permission.ts
│  │  ├─ main.tsx
│  │  ├─ routes
│  │  │  ├─ app-root.tsx
│  │  │  ├─ index.ts
│  │  │  ├─ protected-route.tsx
│  │  │  └─ routes.tsx
│  │  ├─ store
│  │  │  ├─ app-reducer.ts
│  │  │  ├─ index.ts
│  │  │  ├─ middleware.ts
│  │  │  └─ store.ts
│  │  ├─ theme
│  │  │  ├─ components.ts
│  │  │  └─ index.ts
│  │  ├─ utils
│  │  │  ├─ helpers
│  │  │  │  ├─ date.ts
│  │  │  │  ├─ format-api-error.ts
│  │  │  │  ├─ get-error-message.ts
│  │  │  │  ├─ get-notice-permission.ts
│  │  │  │  └─ get-query-string.ts
│  │  │  └─ type
│  │  │     └─ misc.ts
│  │  └─ vite-env.d.ts
│  ├─ tsconfig.json
│  ├─ tsconfig.node.json
│  └─ vite.config.ts
└─ seed_db
   ├─ README.md
   ├─ seed-db.sql
   └─ tables.sql

```