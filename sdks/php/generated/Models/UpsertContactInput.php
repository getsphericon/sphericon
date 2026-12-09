<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\Date;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * One contact to upsert, matched by its alias keys (subject id, email, phone). An alias key fillsonly a contact that has none; every other attribute given replaces the contact's, and null clearsit.
*/
class UpsertContactInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new UpsertContactInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return UpsertContactInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): UpsertContactInput {
        return new UpsertContactInput();
    }

    /**
     * Gets the avatar property value. https URL of the contact's photo
     * @return string|null
    */
    public function getAvatar(): ?string {
        $val = $this->getBackingStore()->get('avatar');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'avatar'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the birthday property value. Date of birth
     * @return Date|null
    */
    public function getBirthday(): ?Date {
        $val = $this->getBackingStore()->get('birthday');
        if (is_null($val) || $val instanceof Date) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'birthday'");
    }

    /**
     * Gets the city property value. City
     * @return string|null
    */
    public function getCity(): ?string {
        $val = $this->getBackingStore()->get('city');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'city'");
    }

    /**
     * Gets the country property value. ISO 3166-1 alpha-2 country code
     * @return string|null
    */
    public function getCountry(): ?string {
        $val = $this->getBackingStore()->get('country');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'country'");
    }

    /**
     * Gets the customFields property value. Typed custom field values keyed by the field's machine key, merged into the contact's. A newkey's first value sets the field's type: a boolean, a number, a date (an ISO string:`2026-01-15T10:00:00Z`, `2026-01-15T10:00:00` or `2026-01-15`, the last two read in theWorkspace time zone) or text. Send a date without time as a `YYYY-MM-DD` string, not aJavaScript `Date`: that serializes as UTC and lands on the previous day east of UTC. A valueof a field the workspace has whose type does not read it (`"42"` for a number field, anyobject, list or null) fails the item, naming the field
     * @return UpsertContactInput_customFields|null
    */
    public function getCustomFields(): ?UpsertContactInput_customFields {
        $val = $this->getBackingStore()->get('customFields');
        if (is_null($val) || $val instanceof UpsertContactInput_customFields) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'customFields'");
    }

    /**
     * Gets the email property value. Email address — an alias key
     * @return string|null
    */
    public function getEmail(): ?string {
        $val = $this->getBackingStore()->get('email');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'email'");
    }

    /**
     * Gets the emailConsent property value. The evidence of the email consent the contact's address gave outside sphericon: records an`imported` email confirmation for the address, as `POST /confirmations` does, which a workspacerequiring confirmed opt-in needs to mail it. It lifts no opt-out, and a confirmation alreadystanding that is stronger stays. An item with it and no email fails
     * @return ImportedConsentEvidence|null
    */
    public function getEmailConsent(): ?ImportedConsentEvidence {
        $val = $this->getBackingStore()->get('emailConsent');
        if (is_null($val) || $val instanceof ImportedConsentEvidence) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'emailConsent'");
    }

    /**
     * Gets the engagementTracking property value. The Engagement tracking consent the contact's Destinations gave outside sphericon, recorded as`imported`, as `POST /engagement-tracking-consents` does. An item with consent for its emailand no email fails, and so does one with consent for its phone and no phone
     * @return ContactEngagementTrackingInput|null
    */
    public function getEngagementTracking(): ?ContactEngagementTrackingInput {
        $val = $this->getBackingStore()->get('engagementTracking');
        if (is_null($val) || $val instanceof ContactEngagementTrackingInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'engagementTracking'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'avatar' => fn(ParseNode $n) => $o->setAvatar($n->getStringValue()),
            'birthday' => fn(ParseNode $n) => $o->setBirthday($n->getDateValue()),
            'city' => fn(ParseNode $n) => $o->setCity($n->getStringValue()),
            'country' => fn(ParseNode $n) => $o->setCountry($n->getStringValue()),
            'customFields' => fn(ParseNode $n) => $o->setCustomFields($n->getObjectValue([UpsertContactInput_customFields::class, 'createFromDiscriminatorValue'])),
            'email' => fn(ParseNode $n) => $o->setEmail($n->getStringValue()),
            'emailConsent' => fn(ParseNode $n) => $o->setEmailConsent($n->getObjectValue([ImportedConsentEvidence::class, 'createFromDiscriminatorValue'])),
            'engagementTracking' => fn(ParseNode $n) => $o->setEngagementTracking($n->getObjectValue([ContactEngagementTrackingInput::class, 'createFromDiscriminatorValue'])),
            'firstName' => fn(ParseNode $n) => $o->setFirstName($n->getStringValue()),
            'lastName' => fn(ParseNode $n) => $o->setLastName($n->getStringValue()),
            'locale' => fn(ParseNode $n) => $o->setLocale($n->getStringValue()),
            'phone' => fn(ParseNode $n) => $o->setPhone($n->getStringValue()),
            'smsConsent' => fn(ParseNode $n) => $o->setSmsConsent($n->getObjectValue([ImportedConsentEvidence::class, 'createFromDiscriminatorValue'])),
            'subjectId' => fn(ParseNode $n) => $o->setSubjectId($n->getStringValue()),
            'tags' => function (ParseNode $n) {
                $val = $n->getCollectionOfPrimitiveValues();
                if (is_array($val)) {
                    TypeUtils::validateCollectionValues($val, 'string');
                }
                /** @var array<string>|null $val */
                $this->setTags($val);
            },
            'timeZone' => fn(ParseNode $n) => $o->setTimeZone($n->getStringValue()),
        ];
    }

    /**
     * Gets the firstName property value. First name
     * @return string|null
    */
    public function getFirstName(): ?string {
        $val = $this->getBackingStore()->get('firstName');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'firstName'");
    }

    /**
     * Gets the lastName property value. Last name
     * @return string|null
    */
    public function getLastName(): ?string {
        $val = $this->getBackingStore()->get('lastName');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'lastName'");
    }

    /**
     * Gets the locale property value. BCP 47 language tag
     * @return string|null
    */
    public function getLocale(): ?string {
        $val = $this->getBackingStore()->get('locale');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'locale'");
    }

    /**
     * Gets the phone property value. Phone number — an alias key, stored in E.164 (`+14155550100`). A number without a country codeis read with the contact's `country`; one that does not parse is refused on `phone`
     * @return string|null
    */
    public function getPhone(): ?string {
        $val = $this->getBackingStore()->get('phone');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'phone'");
    }

    /**
     * Gets the smsConsent property value. The evidence of the SMS consent the contact's phone gave outside sphericon: records an`imported` SMS confirmation for the phone, as `POST /confirmations` does. Without it a phonestays unreachable on SMS. An item with it and no phone fails
     * @return ImportedConsentEvidence|null
    */
    public function getSmsConsent(): ?ImportedConsentEvidence {
        $val = $this->getBackingStore()->get('smsConsent');
        if (is_null($val) || $val instanceof ImportedConsentEvidence) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'smsConsent'");
    }

    /**
     * Gets the subjectId property value. The customer's own user id — an alias key
     * @return string|null
    */
    public function getSubjectId(): ?string {
        $val = $this->getBackingStore()->get('subjectId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'subjectId'");
    }

    /**
     * Gets the tags property value. Names of Tags to add to the contact, each created on first use. A Tag the contact has stays asit is, and none is removed
     * @return array<string>|null
    */
    public function getTags(): ?array {
        $val = $this->getBackingStore()->get('tags');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, 'string');
            /** @var array<string>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'tags'");
    }

    /**
     * Gets the timeZone property value. IANA time zone identifier
     * @return string|null
    */
    public function getTimeZone(): ?string {
        $val = $this->getBackingStore()->get('timeZone');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'timeZone'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('avatar', $this->getAvatar());
        $writer->writeDateValue('birthday', $this->getBirthday());
        $writer->writeStringValue('city', $this->getCity());
        $writer->writeStringValue('country', $this->getCountry());
        $writer->writeObjectValue('customFields', $this->getCustomFields());
        $writer->writeStringValue('email', $this->getEmail());
        $writer->writeObjectValue('emailConsent', $this->getEmailConsent());
        $writer->writeObjectValue('engagementTracking', $this->getEngagementTracking());
        $writer->writeStringValue('firstName', $this->getFirstName());
        $writer->writeStringValue('lastName', $this->getLastName());
        $writer->writeStringValue('locale', $this->getLocale());
        $writer->writeStringValue('phone', $this->getPhone());
        $writer->writeObjectValue('smsConsent', $this->getSmsConsent());
        $writer->writeStringValue('subjectId', $this->getSubjectId());
        $writer->writeCollectionOfPrimitiveValues('tags', $this->getTags());
        $writer->writeStringValue('timeZone', $this->getTimeZone());
    }

    /**
     * Sets the avatar property value. https URL of the contact's photo
     * @param string|null $value Value to set for the avatar property.
    */
    public function setAvatar(?string $value): void {
        $this->getBackingStore()->set('avatar', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the birthday property value. Date of birth
     * @param Date|null $value Value to set for the birthday property.
    */
    public function setBirthday(?Date $value): void {
        $this->getBackingStore()->set('birthday', $value);
    }

    /**
     * Sets the city property value. City
     * @param string|null $value Value to set for the city property.
    */
    public function setCity(?string $value): void {
        $this->getBackingStore()->set('city', $value);
    }

    /**
     * Sets the country property value. ISO 3166-1 alpha-2 country code
     * @param string|null $value Value to set for the country property.
    */
    public function setCountry(?string $value): void {
        $this->getBackingStore()->set('country', $value);
    }

    /**
     * Sets the customFields property value. Typed custom field values keyed by the field's machine key, merged into the contact's. A newkey's first value sets the field's type: a boolean, a number, a date (an ISO string:`2026-01-15T10:00:00Z`, `2026-01-15T10:00:00` or `2026-01-15`, the last two read in theWorkspace time zone) or text. Send a date without time as a `YYYY-MM-DD` string, not aJavaScript `Date`: that serializes as UTC and lands on the previous day east of UTC. A valueof a field the workspace has whose type does not read it (`"42"` for a number field, anyobject, list or null) fails the item, naming the field
     * @param UpsertContactInput_customFields|null $value Value to set for the customFields property.
    */
    public function setCustomFields(?UpsertContactInput_customFields $value): void {
        $this->getBackingStore()->set('customFields', $value);
    }

    /**
     * Sets the email property value. Email address — an alias key
     * @param string|null $value Value to set for the email property.
    */
    public function setEmail(?string $value): void {
        $this->getBackingStore()->set('email', $value);
    }

    /**
     * Sets the emailConsent property value. The evidence of the email consent the contact's address gave outside sphericon: records an`imported` email confirmation for the address, as `POST /confirmations` does, which a workspacerequiring confirmed opt-in needs to mail it. It lifts no opt-out, and a confirmation alreadystanding that is stronger stays. An item with it and no email fails
     * @param ImportedConsentEvidence|null $value Value to set for the emailConsent property.
    */
    public function setEmailConsent(?ImportedConsentEvidence $value): void {
        $this->getBackingStore()->set('emailConsent', $value);
    }

    /**
     * Sets the engagementTracking property value. The Engagement tracking consent the contact's Destinations gave outside sphericon, recorded as`imported`, as `POST /engagement-tracking-consents` does. An item with consent for its emailand no email fails, and so does one with consent for its phone and no phone
     * @param ContactEngagementTrackingInput|null $value Value to set for the engagementTracking property.
    */
    public function setEngagementTracking(?ContactEngagementTrackingInput $value): void {
        $this->getBackingStore()->set('engagementTracking', $value);
    }

    /**
     * Sets the firstName property value. First name
     * @param string|null $value Value to set for the firstName property.
    */
    public function setFirstName(?string $value): void {
        $this->getBackingStore()->set('firstName', $value);
    }

    /**
     * Sets the lastName property value. Last name
     * @param string|null $value Value to set for the lastName property.
    */
    public function setLastName(?string $value): void {
        $this->getBackingStore()->set('lastName', $value);
    }

    /**
     * Sets the locale property value. BCP 47 language tag
     * @param string|null $value Value to set for the locale property.
    */
    public function setLocale(?string $value): void {
        $this->getBackingStore()->set('locale', $value);
    }

    /**
     * Sets the phone property value. Phone number — an alias key, stored in E.164 (`+14155550100`). A number without a country codeis read with the contact's `country`; one that does not parse is refused on `phone`
     * @param string|null $value Value to set for the phone property.
    */
    public function setPhone(?string $value): void {
        $this->getBackingStore()->set('phone', $value);
    }

    /**
     * Sets the smsConsent property value. The evidence of the SMS consent the contact's phone gave outside sphericon: records an`imported` SMS confirmation for the phone, as `POST /confirmations` does. Without it a phonestays unreachable on SMS. An item with it and no phone fails
     * @param ImportedConsentEvidence|null $value Value to set for the smsConsent property.
    */
    public function setSmsConsent(?ImportedConsentEvidence $value): void {
        $this->getBackingStore()->set('smsConsent', $value);
    }

    /**
     * Sets the subjectId property value. The customer's own user id — an alias key
     * @param string|null $value Value to set for the subjectId property.
    */
    public function setSubjectId(?string $value): void {
        $this->getBackingStore()->set('subjectId', $value);
    }

    /**
     * Sets the tags property value. Names of Tags to add to the contact, each created on first use. A Tag the contact has stays asit is, and none is removed
     * @param array<string>|null $value Value to set for the tags property.
    */
    public function setTags(?array $value): void {
        $this->getBackingStore()->set('tags', $value);
    }

    /**
     * Sets the timeZone property value. IANA time zone identifier
     * @param string|null $value Value to set for the timeZone property.
    */
    public function setTimeZone(?string $value): void {
        $this->getBackingStore()->set('timeZone', $value);
    }

}
