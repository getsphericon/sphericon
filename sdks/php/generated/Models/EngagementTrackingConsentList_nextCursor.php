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
 * Composed type wrapper for classes EngagementTrackingConsentList_nextCursorMember1, string
*/
class EngagementTrackingConsentList_nextCursor implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new EngagementTrackingConsentList_nextCursor and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return EngagementTrackingConsentList_nextCursor
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): EngagementTrackingConsentList_nextCursor {
        $result = new EngagementTrackingConsentList_nextCursor();
        if ($parseNode->getStringValue() !== null) {
            $result->setString($parseNode->getStringValue());
        } else {
            $result->setEngagementTrackingConsentListNextCursorMember1(new EngagementTrackingConsentList_nextCursorMember1());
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
     * Gets the EngagementTrackingConsentList_nextCursorMember1 property value. Composed type representation for type EngagementTrackingConsentList_nextCursorMember1
     * @return EngagementTrackingConsentList_nextCursorMember1|null
    */
    public function getEngagementTrackingConsentListNextCursorMember1(): ?EngagementTrackingConsentList_nextCursorMember1 {
        $val = $this->getBackingStore()->get('engagementTrackingConsentList_nextCursorMember1');
        if (is_null($val) || $val instanceof EngagementTrackingConsentList_nextCursorMember1) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'engagementTrackingConsentList_nextCursorMember1'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getEngagementTrackingConsentListNextCursorMember1() !== null) {
            return ParseNodeHelper::mergeDeserializersForIntersectionWrapper($this->getEngagementTrackingConsentListNextCursorMember1());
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
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getString() !== null) {
            $writer->writeStringValue(null, $this->getString());
        } else {
            $writer->writeObjectValue(null, $this->getEngagementTrackingConsentListNextCursorMember1());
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
     * Sets the EngagementTrackingConsentList_nextCursorMember1 property value. Composed type representation for type EngagementTrackingConsentList_nextCursorMember1
     * @param EngagementTrackingConsentList_nextCursorMember1|null $value Value to set for the EngagementTrackingConsentList_nextCursorMember1 property.
    */
    public function setEngagementTrackingConsentListNextCursorMember1(?EngagementTrackingConsentList_nextCursorMember1 $value): void {
        $this->getBackingStore()->set('engagementTrackingConsentList_nextCursorMember1', $value);
    }

    /**
     * Sets the string property value. Composed type representation for type string
     * @param string|null $value Value to set for the string property.
    */
    public function setString(?string $value): void {
        $this->getBackingStore()->set('string', $value);
    }

}
