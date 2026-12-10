<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * A page of Engagement tracking consents. Newest first with the id as the tiebreaker (ADR 0222); it counts no total: follow `nextCursor` until it is null.
*/
class EngagementTrackingConsentList implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new EngagementTrackingConsentList and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return EngagementTrackingConsentList
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): EngagementTrackingConsentList {
        return new EngagementTrackingConsentList();
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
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
        $o = $this;
        return  [
            'items' => fn(ParseNode $n) => $o->setItems($n->getCollectionOfObjectValues([EngagementTrackingConsentResource::class, 'createFromDiscriminatorValue'])),
            'nextCursor' => fn(ParseNode $n) => $o->setNextCursor($n->getObjectValue([EngagementTrackingConsentList_nextCursor::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the items property value. The items property
     * @return array<EngagementTrackingConsentResource>|null
    */
    public function getItems(): ?array {
        $val = $this->getBackingStore()->get('items');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, EngagementTrackingConsentResource::class);
            /** @var array<EngagementTrackingConsentResource>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'items'");
    }

    /**
     * Gets the nextCursor property value. Pass as `cursor` for the next page; null on the last page
     * @return EngagementTrackingConsentList_nextCursor|null
    */
    public function getNextCursor(): ?EngagementTrackingConsentList_nextCursor {
        $val = $this->getBackingStore()->get('nextCursor');
        if (is_null($val) || $val instanceof EngagementTrackingConsentList_nextCursor) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'nextCursor'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeCollectionOfObjectValues('items', $this->getItems());
        $writer->writeObjectValue('nextCursor', $this->getNextCursor());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the items property value. The items property
     * @param array<EngagementTrackingConsentResource>|null $value Value to set for the items property.
    */
    public function setItems(?array $value): void {
        $this->getBackingStore()->set('items', $value);
    }

    /**
     * Sets the nextCursor property value. Pass as `cursor` for the next page; null on the last page
     * @param EngagementTrackingConsentList_nextCursor|null $value Value to set for the nextCursor property.
    */
    public function setNextCursor(?EngagementTrackingConsentList_nextCursor $value): void {
        $this->getBackingStore()->set('nextCursor', $value);
    }

}
