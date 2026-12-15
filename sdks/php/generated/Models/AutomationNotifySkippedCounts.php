<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * How many times a Notify step was skipped, by reason
*/
class AutomationNotifySkippedCounts implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AutomationNotifySkippedCounts and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AutomationNotifySkippedCounts
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AutomationNotifySkippedCounts {
        return new AutomationNotifySkippedCounts();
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
            'noMembers' => fn(ParseNode $n) => $o->setNoMembers($n->getIntegerValue()),
            'noSystemSender' => fn(ParseNode $n) => $o->setNoSystemSender($n->getIntegerValue()),
            'notifyCap' => fn(ParseNode $n) => $o->setNotifyCap($n->getIntegerValue()),
            'renderFailed' => fn(ParseNode $n) => $o->setRenderFailed($n->getIntegerValue()),
        ];
    }

    /**
     * Gets the noMembers property value. Every Member the Step names had left the Workspace
     * @return int|null
    */
    public function getNoMembers(): ?int {
        $val = $this->getBackingStore()->get('noMembers');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'noMembers'");
    }

    /**
     * Gets the noSystemSender property value. The Instance has no outbound mail, so no System sender
     * @return int|null
    */
    public function getNoSystemSender(): ?int {
        $val = $this->getBackingStore()->get('noSystemSender');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'noSystemSender'");
    }

    /**
     * Gets the notifyCap property value. The Workspace's hourly cap of Notices was reached
     * @return int|null
    */
    public function getNotifyCap(): ?int {
        $val = $this->getBackingStore()->get('notifyCap');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'notifyCap'");
    }

    /**
     * Gets the renderFailed property value. The text could not be rendered with the Contact's data
     * @return int|null
    */
    public function getRenderFailed(): ?int {
        $val = $this->getBackingStore()->get('renderFailed');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'renderFailed'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeIntegerValue('noMembers', $this->getNoMembers());
        $writer->writeIntegerValue('noSystemSender', $this->getNoSystemSender());
        $writer->writeIntegerValue('notifyCap', $this->getNotifyCap());
        $writer->writeIntegerValue('renderFailed', $this->getRenderFailed());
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
     * Sets the noMembers property value. Every Member the Step names had left the Workspace
     * @param int|null $value Value to set for the noMembers property.
    */
    public function setNoMembers(?int $value): void {
        $this->getBackingStore()->set('noMembers', $value);
    }

    /**
     * Sets the noSystemSender property value. The Instance has no outbound mail, so no System sender
     * @param int|null $value Value to set for the noSystemSender property.
    */
    public function setNoSystemSender(?int $value): void {
        $this->getBackingStore()->set('noSystemSender', $value);
    }

    /**
     * Sets the notifyCap property value. The Workspace's hourly cap of Notices was reached
     * @param int|null $value Value to set for the notifyCap property.
    */
    public function setNotifyCap(?int $value): void {
        $this->getBackingStore()->set('notifyCap', $value);
    }

    /**
     * Sets the renderFailed property value. The text could not be rendered with the Contact's data
     * @param int|null $value Value to set for the renderFailed property.
    */
    public function setRenderFailed(?int $value): void {
        $this->getBackingStore()->set('renderFailed', $value);
    }

}
