<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\ComposedTypeWrapper;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\ParseNodeHelper;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Composed type wrapper for classes string, TelegramEngagementTrackingDeniedWebhookEvent_subjectMember1
*/
class TelegramEngagementTrackingDeniedWebhookEvent_subject implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new TelegramEngagementTrackingDeniedWebhookEvent_subject and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return TelegramEngagementTrackingDeniedWebhookEvent_subject
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): TelegramEngagementTrackingDeniedWebhookEvent_subject {
        $result = new TelegramEngagementTrackingDeniedWebhookEvent_subject();
        if ($parseNode->getStringValue() !== null) {
            $result->setString($parseNode->getStringValue());
        } else {
            $result->setTelegramEngagementTrackingDeniedWebhookEventSubjectMember1(new TelegramEngagementTrackingDeniedWebhookEvent_subjectMember1());
        }
        return $result;
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getTelegramEngagementTrackingDeniedWebhookEventSubjectMember1() !== null) {
            return ParseNodeHelper::mergeDeserializersForIntersectionWrapper($this->getTelegramEngagementTrackingDeniedWebhookEventSubjectMember1());
        }
        return [];
    }

    /**
     * Gets the string property value. Composed type representation for type string
     * @return string|null
    */
    public function getString(): ?string {
        $val = $this->getBackingStore()->get('string');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'string'");
    }

    /**
     * Gets the TelegramEngagementTrackingDeniedWebhookEvent_subjectMember1 property value. Composed type representation for type TelegramEngagementTrackingDeniedWebhookEvent_subjectMember1
     * @return TelegramEngagementTrackingDeniedWebhookEvent_subjectMember1|null
    */
    public function getTelegramEngagementTrackingDeniedWebhookEventSubjectMember1(): ?TelegramEngagementTrackingDeniedWebhookEvent_subjectMember1 {
        $val = $this->getBackingStore()->get('telegramEngagementTrackingDeniedWebhookEvent_subjectMember1');
        if (is_null($val) || $val instanceof TelegramEngagementTrackingDeniedWebhookEvent_subjectMember1) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'telegramEngagementTrackingDeniedWebhookEvent_subjectMember1'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getString() !== null) {
            $writer->writeStringValue(null, $this->getString());
        } else {
            $writer->writeObjectValue(null, $this->getTelegramEngagementTrackingDeniedWebhookEventSubjectMember1());
        }
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the string property value. Composed type representation for type string
     * @param string|null $value Value to set for the string property.
    */
    public function setString(?string $value): void {
        $this->getBackingStore()->set('string', $value);
    }

    /**
     * Sets the TelegramEngagementTrackingDeniedWebhookEvent_subjectMember1 property value. Composed type representation for type TelegramEngagementTrackingDeniedWebhookEvent_subjectMember1
     * @param TelegramEngagementTrackingDeniedWebhookEvent_subjectMember1|null $value Value to set for the TelegramEngagementTrackingDeniedWebhookEvent_subjectMember1 property.
    */
    public function setTelegramEngagementTrackingDeniedWebhookEventSubjectMember1(?TelegramEngagementTrackingDeniedWebhookEvent_subjectMember1 $value): void {
        $this->getBackingStore()->set('telegramEngagementTrackingDeniedWebhookEvent_subjectMember1', $value);
    }

}
